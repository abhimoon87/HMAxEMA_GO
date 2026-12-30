package hmaxema

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const DefaultBaseURL = "http://127.0.0.1:19837"

// Client talks strictly over loopback HTTP to HMAxEMA_GO/engine_bridge/local_server.py.
type Client struct {
	BaseURL  string
	HTTP     *http.Client
	SlowHTTP *http.Client

	mu        sync.Mutex
	sidecarMu sync.Mutex
	sidecar   *exec.Cmd
}

func NewClient(baseURL string) *Client {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultBaseURL
	}
	return &Client{
		BaseURL:  strings.TrimRight(baseURL, "/"),
		HTTP:     &http.Client{Timeout: 8 * time.Second},
		SlowHTTP: &http.Client{Timeout: 90 * time.Second},
	}
}

// IsLoopbackURL mirrors engine_bridge's loopback-only restriction.
func IsLoopbackURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "http" || u.Hostname() == "" || u.User != nil {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

// FormatSymbol normalizes scanner tickers into OpenBar US:/NSE:/BSE: format.
func FormatSymbol(marketCode, ticker string) string {
	t := strings.ToUpper(strings.TrimSpace(ticker))
	if t == "" || strings.HasPrefix(t, "^") || strings.Contains(t, ":") {
		return t
	}
	if strings.EqualFold(marketCode, "US") {
		r := strings.NewReplacer(".", "-", "/", "-")
		return "US:" + r.Replace(t)
	}
	if strings.HasSuffix(t, ".BO") {
		return "BSE:" + strings.TrimSuffix(t, ".BO")
	}
	if strings.HasSuffix(t, ".NS") {
		return "NSE:" + strings.TrimSuffix(t, ".NS")
	}
	return "NSE:" + t
}

// MapTimeframe converts scanner D/W/M to OpenBar intervals.
func MapTimeframe(tf string) string {
	switch strings.ToUpper(strings.TrimSpace(tf)) {
	case "W":
		return "1w"
	case "M":
		return "1M"
	default:
		return "1d"
	}
}

// ── Wire structs ────────────────────────────────────────────────────

type HealthResponse struct {
	OK         bool   `json:"ok"`
	Scanning   bool   `json:"scanning"`
	APIVersion string `json:"api_version"`
}

type KeyLabel struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type MetaResponse struct {
	Market       string         `json:"market"`
	Markets      []string       `json:"markets"`
	Universes    []string       `json:"universes"`
	Strategies   []KeyLabel     `json:"strategies"`
	Timeframes   []KeyLabel     `json:"timeframes"`
	Periods      []KeyLabel     `json:"periods"`
	TrendFilters []string       `json:"trend_filters"`
	Ratings      []string       `json:"ratings"`
	Settings     map[string]any `json:"settings"`
}

// FlexBool unmarshals JSON booleans as well as Python/SQLite "True"/"False" strings and 0/1 numbers.
type FlexBool bool

func (b *FlexBool) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	switch strings.ToLower(strings.Trim(s, `"`)) {
	case "true", "1", "yes":
		*b = true
	case "false", "0", "no", "null", "":
		*b = false
	default:
		return fmt.Errorf("invalid bool %s", s)
	}
	return nil
}

type ResultRow struct {
	Ticker               string         `json:"ticker"`
	Total                float64        `json:"total"`
	CombinedRating       string         `json:"combined_rating"`
	EntrySignal          FlexBool       `json:"entry_signal"`
	SellSignal           FlexBool       `json:"sell_signal"`
	State                string         `json:"state"`
	Close                float64        `json:"close"`
	MABullish            FlexBool       `json:"ma_bullish"`
	MACrossedAbove       FlexBool       `json:"ma_crossed_above"`
	MACrossedBelow       FlexBool       `json:"ma_crossed_below"`
	CrossoverBarsAgo     *int           `json:"crossover_bars_ago"`
	BearCrossoverBarsAgo *int           `json:"bear_crossover_bars_ago"`
	AbovePOC             FlexBool       `json:"above_poc"`
	CloseAboveBoth       FlexBool       `json:"close_above_both_ma"`
	VPPoc                float64        `json:"vp_poc"`
	VolumeScore          float64        `json:"volume"`
	RelStr               float64        `json:"rel_str"`
	RSIVal               *float64       `json:"rsi_val"`
	ADXVal               float64        `json:"adx_val"`
	PC1M                 float64        `json:"pc1m"`
	TrendDir             string         `json:"trend_dir"`
	Fundamentals         float64        `json:"fundamentals"`
	VolatStat            string         `json:"volat_stat"`
	IsSideways           FlexBool       `json:"is_sideways"`
	PxTail               []float64      `json:"px_tail"`
	Sector               string         `json:"_ml_sector"`
	EntryMissing         []string       `json:"entry_missing"`
	SellMissing          []string       `json:"sell_missing"`
	V4Signal             string         `json:"v4_signal"`
	V4Reason             string         `json:"v4_reason"`
	FIIIsBuying          *FlexBool      `json:"_fii_is_buying"`
	DIIIsBuying          *FlexBool      `json:"_dii_is_buying"`
	Shareholding         map[string]any `json:"_shareholding"`
	PromoterHolding      *float64       `json:"_promoter_holding"`
	NewsSentiment        string         `json:"_news_sentiment"`
	NewsScore            *float64       `json:"_news_score"`
	NewsItems            []NewsItem     `json:"_news_items"`
}

// HasFIIDII mirrors scanner/shared/constants.py:has_fii_dii.
func (r ResultRow) HasFIIDII() bool {
	if r.FIIIsBuying != nil || r.DIIIsBuying != nil {
		return true
	}
	if r.Shareholding != nil {
		if ser, ok := r.Shareholding["series"].(map[string]any); ok {
			if _, okF := ser["foreign_institutions"]; okF {
				return true
			}
			if _, okD := ser["domestic_institutions"]; okD {
				return true
			}
		}
	}
	return false
}

type ResultsResponse struct {
	ScanID  *int        `json:"scan_id"`
	Rows    []ResultRow `json:"rows"`
	Version int         `json:"version"`
	Running bool        `json:"running"`
	Source  string      `json:"source"`
}

type ScanRequest struct {
	Market      string         `json:"market"`
	Universe    string         `json:"universe"`
	Period      string         `json:"period"`
	Timeframe   string         `json:"timeframe"`
	TrendFilter string         `json:"trend_filter"`
	Settings    map[string]any `json:"settings,omitempty"`
}

type ScanStatus struct {
	Running   bool     `json:"running"`
	Progress  float64  `json:"progress"`
	Message   string   `json:"message"`
	RowsCount int      `json:"rows_count"`
	Version   int      `json:"version"`
	Warnings  []string `json:"warnings"`
	Error     *string  `json:"error"`
	Logs      []string `json:"logs"`
	Market    string   `json:"market"`
}

type SignalItem struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Role  string `json:"role"`
}

type ScoreCatItem struct {
	Name  string  `json:"name"`
	Key   string  `json:"key"`
	Score float64 `json:"score"`
	Max   float64 `json:"max"`
	Role  string  `json:"role"`
}

type DetailResponse struct {
	Ticker         string         `json:"ticker"`
	Row            ResultRow      `json:"row"`
	Signals        []SignalItem   `json:"signals"`
	ScoreBreakdown []ScoreCatItem `json:"score_breakdown"`
	Reasons        []string       `json:"reasons"`
}

type ExportResponse struct {
	Filename string `json:"filename"`
	Path     string `json:"path"`
	Rows     int    `json:"rows"`
}

type IndexQuote struct {
	Symbol string  `json:"symbol"`
	Label  string  `json:"label"`
	Level  float64 `json:"level"`
	Change float64 `json:"change"`
	Pct    float64 `json:"pct"`
}

type MarketResponse struct {
	Available bool         `json:"available"`
	Market    string       `json:"market"`
	Symbol    string       `json:"symbol"`
	Label     string       `json:"label"`
	Level     float64      `json:"level"`
	Change    float64      `json:"change"`
	Pct       float64      `json:"pct"`
	Quotes    []IndexQuote `json:"quotes"`
}

type SettingBound struct {
	Type string   `json:"type"`
	Min  *float64 `json:"min"`
	Max  *float64 `json:"max"`
}

type SettingsSchemaResponse struct {
	Defaults   map[string]any          `json:"defaults"`
	Bounds     map[string]SettingBound `json:"bounds"`
	Strategies map[string]string       `json:"strategies"`
	MATypes    []string                `json:"ma_types"`
	EntryModes []string                `json:"entry_modes"`
}

type SettingsResponse struct {
	Settings map[string]any `json:"settings"`
}

type ScansResponse struct {
	Scans []map[string]any `json:"scans"`
}

type WatchlistImportResponse struct {
	Tickers []string `json:"tickers"`
	Count   int      `json:"count"`
}

type BacktestStatusResponse struct {
	Running  bool   `json:"running"`
	OK       *bool  `json:"ok"`
	Message  string `json:"message"`
	HTMLPath string `json:"html_path"`
	CSVPath  string `json:"csv_path"`
}

type CacheStatusResponse struct {
	Negative   map[string]any `json:"negative"`
	Enrichment map[string]any `json:"enrichment"`
	Price      map[string]any `json:"price"`
}

type AuditResponse struct {
	Audit map[string]any `json:"audit"`
}

type AuditApplyResponse struct {
	Applied any  `json:"applied"`
	DryRun  bool `json:"dry_run"`
}

type NewsItem struct {
	Title     string `json:"title"`
	URL       string `json:"url"`
	Link      string `json:"link"`
	Source    string `json:"provider"`
	Published string `json:"date"`
	Sentiment string `json:"sentiment"`
}

type NewsResponse struct {
	Ticker string     `json:"ticker"`
	Items  []NewsItem `json:"items"`
}

type ArticleResponse struct {
	URL  string `json:"url"`
	Text string `json:"text"`
}

type ResearchResponse struct {
	Ticker  string           `json:"ticker"`
	Results []map[string]any `json:"results"`
}

type IndiaInstitutionalResponse struct {
	Available       bool           `json:"available"`
	Ticker          string         `json:"ticker"`
	Shareholding    map[string]any `json:"shareholding"`
	PromoterHolding *float64       `json:"promoter_holding"`
	FIIFlow         map[string]any `json:"fii_flow"`
	DIIFlow         map[string]any `json:"dii_flow"`
	FIILatest       map[string]any `json:"fii_latest"`
}

type IndiaPeersResponse struct {
	Available bool             `json:"available"`
	Ticker    string           `json:"ticker"`
	Peers     []map[string]any `json:"peers"`
}

type IndiaQuarterlyResponse struct {
	Available bool `json:"available"`
	Ticker    string `json:"ticker"`
	Quarterly any  `json:"quarterly"`
}

// ── HTTP helpers ────────────────────────────────────────────────────

func (c *Client) doJSON(ctx context.Context, method, path string, in, out any) error {
	return c.doJSONWith(ctx, c.HTTP, method, path, in, out)
}

func (c *Client) doSlowJSON(ctx context.Context, method, path string, in, out any) error {
	hc := c.SlowHTTP
	if hc == nil {
		hc = c.HTTP
	}
	return c.doJSONWith(ctx, hc, method, path, in, out)
}

func (c *Client) doJSONWith(ctx context.Context, hc *http.Client, method, path string, in, out any) error {
	if !IsLoopbackURL(c.BaseURL) {
		return errors.New("HMAxEMA bridge URL must be loopback http://")
	}
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16*1024*1024))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var er struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(data, &er)
		if er.Error != "" {
			return fmt.Errorf("bridge HTTP %d: %s", resp.StatusCode, er.Error)
		}
		return fmt.Errorf("bridge HTTP %d", resp.StatusCode)
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

func (c *Client) Health(ctx context.Context) (HealthResponse, error) {
	var out HealthResponse
	err := c.doJSON(ctx, http.MethodGet, "/health", nil, &out)
	return out, err
}

func (c *Client) Meta(ctx context.Context, marketCode string) (MetaResponse, error) {
	q := ""
	if marketCode != "" {
		q = "?market=" + url.QueryEscape(marketCode)
	}
	var out MetaResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/meta"+q, nil, &out)
	return out, err
}

func (c *Client) Results(ctx context.Context, marketCode string) (ResultsResponse, error) {
	q := ""
	if marketCode != "" {
		q = "?market=" + url.QueryEscape(marketCode)
	}
	var out ResultsResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/results"+q, nil, &out)
	return out, err
}

func (c *Client) StartScan(ctx context.Context, req ScanRequest) error {
	return c.doJSON(ctx, http.MethodPost, "/api/scan", req, nil)
}

func (c *Client) StopScan(ctx context.Context) error {
	return c.doJSON(ctx, http.MethodPost, "/api/scan/stop", map[string]any{}, nil)
}

func (c *Client) Status(ctx context.Context) (ScanStatus, error) {
	var out ScanStatus
	err := c.doJSON(ctx, http.MethodGet, "/api/scan/status", nil, &out)
	return out, err
}

func (c *Client) Detail(ctx context.Context, ticker string) (DetailResponse, error) {
	var out DetailResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/detail/"+url.PathEscape(ticker), nil, &out)
	return out, err
}

func (c *Client) ExportCSV(ctx context.Context, market ...string) (ExportResponse, error) {
	body := map[string]any{}
	if len(market) > 0 && strings.TrimSpace(market[0]) != "" {
		body["market"] = strings.TrimSpace(market[0])
	}
	var out ExportResponse
	err := c.doJSON(ctx, http.MethodPost, "/api/export/csv", body, &out)
	return out, err
}

type ExportHTMLRequest struct {
	Market      string         `json:"market,omitempty"`
	Universe    string         `json:"universe"`
	Timeframe   string         `json:"timeframe,omitempty"`
	Threshold   float64        `json:"threshold"`
	FetchNews   bool           `json:"fetch_news"`
	Filters     map[string]any `json:"filters,omitempty"`
	NewsTickers []string       `json:"news_tickers,omitempty"`
}

func (c *Client) ExportHTML(ctx context.Context, req ExportHTMLRequest) (ExportResponse, error) {
	var out ExportResponse
	err := c.doSlowJSON(ctx, http.MethodPost, "/api/export/html", req, &out)
	return out, err
}

func (c *Client) Market(ctx context.Context, marketCode string) (MarketResponse, error) {
	q := ""
	if marketCode != "" {
		q = "?market=" + url.QueryEscape(marketCode)
	}
	var out MarketResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/market"+q, nil, &out)
	return out, err
}

func (c *Client) GetSettings(ctx context.Context) (map[string]any, error) {
	var out SettingsResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/settings", nil, &out)
	return out.Settings, err
}

func (c *Client) SaveSettings(ctx context.Context, updates map[string]any) (map[string]any, error) {
	var out SettingsResponse
	err := c.doJSON(ctx, http.MethodPost, "/api/settings", map[string]any{"settings": updates}, &out)
	return out.Settings, err
}

func (c *Client) SettingsSchema(ctx context.Context) (SettingsSchemaResponse, error) {
	var out SettingsSchemaResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/settings/schema", nil, &out)
	return out, err
}

func (c *Client) Scans(ctx context.Context, marketCode string, limit int) (ScansResponse, error) {
	v := url.Values{}
	if marketCode != "" {
		v.Set("market", marketCode)
	}
	if limit > 0 {
		v.Set("limit", fmt.Sprintf("%d", limit))
	}
	q := ""
	if enc := v.Encode(); enc != "" {
		q = "?" + enc
	}
	var out ScansResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/scans"+q, nil, &out)
	return out, err
}

func (c *Client) ResultsForScan(ctx context.Context, scanID int, marketCode string) (ResultsResponse, error) {
	v := url.Values{}
	v.Set("scan_id", fmt.Sprintf("%d", scanID))
	if marketCode != "" {
		v.Set("market", marketCode)
	}
	var out ResultsResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/results?"+v.Encode(), nil, &out)
	return out, err
}

func (c *Client) WatchlistImport(ctx context.Context, text string, limit int) (WatchlistImportResponse, error) {
	var out WatchlistImportResponse
	err := c.doJSON(ctx, http.MethodPost, "/api/watchlist/import", map[string]any{"text": text, "limit": limit}, &out)
	return out, err
}

func (c *Client) StartBacktest(ctx context.Context, strategy string) error {
	return c.doJSON(ctx, http.MethodPost, "/api/backtest", map[string]any{"strategy": strategy}, nil)
}

func (c *Client) BacktestStatus(ctx context.Context) (BacktestStatusResponse, error) {
	var out BacktestStatusResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/backtest/status", nil, &out)
	return out, err
}

func (c *Client) CacheStatus(ctx context.Context) (CacheStatusResponse, error) {
	var out CacheStatusResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/cache/status", nil, &out)
	return out, err
}

func (c *Client) CacheClear(ctx context.Context, kind string) error {
	return c.doJSON(ctx, http.MethodPost, "/api/cache/clear?kind="+url.QueryEscape(kind), map[string]any{"kind": kind}, nil)
}

func (c *Client) AuditRun(ctx context.Context, period string) (AuditResponse, error) {
	var out AuditResponse
	err := c.doSlowJSON(ctx, http.MethodPost, "/api/audit/run", map[string]any{"period": period}, &out)
	return out, err
}

func (c *Client) AuditApply(ctx context.Context, dryRun bool) (AuditApplyResponse, error) {
	var out AuditApplyResponse
	err := c.doSlowJSON(ctx, http.MethodPost, "/api/audit/apply", map[string]any{"dry_run": dryRun}, &out)
	return out, err
}

func (c *Client) News(ctx context.Context, ticker string) (NewsResponse, error) {
	var out NewsResponse
	err := c.doSlowJSON(ctx, http.MethodGet, "/api/news/"+url.PathEscape(ticker), nil, &out)
	return out, err
}

func (c *Client) Article(ctx context.Context, rawURL string) (ArticleResponse, error) {
	var out ArticleResponse
	err := c.doSlowJSON(ctx, http.MethodGet, "/api/article?url="+url.QueryEscape(rawURL), nil, &out)
	return out, err
}

func (c *Client) Research(ctx context.Context, ticker string) (ResearchResponse, error) {
	var out ResearchResponse
	err := c.doSlowJSON(ctx, http.MethodGet, "/api/research/"+url.PathEscape(ticker), nil, &out)
	return out, err
}

func (c *Client) IndiaInstitutional(ctx context.Context, ticker string) (IndiaInstitutionalResponse, error) {
	var out IndiaInstitutionalResponse
	err := c.doSlowJSON(ctx, http.MethodGet, "/api/india/institutional/"+url.PathEscape(ticker), nil, &out)
	return out, err
}

func (c *Client) IndiaPeers(ctx context.Context, ticker string) (IndiaPeersResponse, error) {
	var out IndiaPeersResponse
	err := c.doSlowJSON(ctx, http.MethodGet, "/api/india/peers/"+url.PathEscape(ticker), nil, &out)
	return out, err
}

func (c *Client) IndiaQuarterly(ctx context.Context, ticker string) (IndiaQuarterlyResponse, error) {
	var out IndiaQuarterlyResponse
	err := c.doSlowJSON(ctx, http.MethodGet, "/api/india/quarterly/"+url.PathEscape(ticker), nil, &out)
	return out, err
}

// ── Python sidecar lifecycle ────────────────────────────────────────

// resolveRootDir locates the HMAxEMA_GO root containing engine_bridge/local_server.py.
func resolveRootDir(explicit string) string {
	if r := strings.TrimSpace(explicit); r != "" {
		return filepath.Clean(r)
	}
	if r := strings.TrimSpace(os.Getenv("HMAXEMA_GO_ROOT")); r != "" {
		return filepath.Clean(r)
	}
	hasBridge := func(dir string) bool {
		info, err := os.Stat(filepath.Join(dir, "engine_bridge", "local_server.py"))
		return err == nil && !info.IsDir()
	}
	walkUp := func(start string) string {
		dir := filepath.Clean(start)
		for i := 0; i < 6; i++ {
			if hasBridge(dir) {
				return dir
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
		return ""
	}
	if exe, err := os.Executable(); err == nil {
		if found := walkUp(filepath.Dir(exe)); found != "" {
			return found
		}
	}
	if wd, err := os.Getwd(); err == nil {
		if found := walkUp(wd); found != "" {
			return found
		}
	}
	return ""
}

// findPython picks the project venv Python when present, falling back to PATH.
func findPython(rootDir string) string {
	var venvs, bins []string
	if runtime.GOOS == "windows" {
		venvs = []string{filepath.Join(rootDir, ".venv", "Scripts", "python.exe")}
		bins = []string{"python", "py"}
	} else {
		venvs = []string{
			filepath.Join(rootDir, ".venv", "bin", "python3"),
			filepath.Join(rootDir, ".venv", "bin", "python"),
		}
		bins = []string{"python3", "python"}
	}
	for _, p := range venvs {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	for _, name := range bins {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return bins[0]
}

// EnsureSidecar starts engine_bridge/local_server.py if /health is down.
func (c *Client) EnsureSidecar(ctx context.Context, rootDir string) error {
	c.sidecarMu.Lock()
	defer c.sidecarMu.Unlock()
	hCtx, cancel := context.WithTimeout(ctx, 700*time.Millisecond)
	_, err := c.Health(hCtx)
	cancel()
	if err == nil {
		return nil
	}
	rootDir = resolveRootDir(rootDir)
	if rootDir == "" {
		return errors.New("HMAxEMA_GO root not found (set HMAXEMA_GO_ROOT)")
	}
	srv := filepath.Join(rootDir, "engine_bridge", "local_server.py")
	if _, statErr := os.Stat(srv); statErr != nil {
		return fmt.Errorf("engine bridge not found at %s", srv)
	}
	py := findPython(rootDir)
	cmd := exec.Command(py, srv)
	cmd.Dir = rootDir
	if u, parseErr := url.Parse(c.BaseURL); parseErr == nil && u.Port() != "" {
		cmd.Env = append(os.Environ(), "HMAXEMA_BRIDGE_PORT="+u.Port())
	}
	hideSidecarWindow(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start engine bridge: %w", err)
	}
	c.mu.Lock()
	c.sidecar = cmd
	c.mu.Unlock()

	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		pCtx, pCancel := context.WithTimeout(ctx, 500*time.Millisecond)
		_, pErr := c.Health(pCtx)
		pCancel()
		if pErr == nil {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	c.Stop()
	return errors.New("engine bridge started but /health did not respond in time")
}

// Stop stops the Python sidecar process if this Client launched it.
func (c *Client) Stop() {
	c.mu.Lock()
	cmd := c.sidecar
	c.sidecar = nil
	c.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}
}
