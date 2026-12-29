package hmaxema

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestFormatSymbolAndTimeframe(t *testing.T) {
	cases := []struct {
		mkt, in, want string
	}{
		{"US", "BRK.B", "US:BRK-B"},
		{"US", "TCX", "US:TCX"},
		{"IN", "FORCEMOT", "NSE:FORCEMOT"},
		{"IN", "TCS.NS", "NSE:TCS"},
		{"IN", "RELIANCE.BO", "BSE:RELIANCE"},
		{"IN", "NSE:INFY", "NSE:INFY"},
		{"IN", "^NSEI", "^NSEI"},
	}
	for _, tc := range cases {
		if got := FormatSymbol(tc.mkt, tc.in); got != tc.want {
			t.Errorf("FormatSymbol(%q, %q) = %q, want %q", tc.mkt, tc.in, got, tc.want)
		}
	}
	if MapTimeframe("D") != "1d" || MapTimeframe("W") != "1w" || MapTimeframe("M") != "1M" {
		t.Fatal("unexpected timeframe mapping")
	}
}

func TestIsLoopbackURL(t *testing.T) {
	if !IsLoopbackURL("http://127.0.0.1:19837") || !IsLoopbackURL("http://localhost:19837") {
		t.Fatal("expected loopback URLs to be accepted")
	}
	for _, bad := range []string{"https://127.0.0.1:19837", "http://evil.example:19837", "http://user:pw@127.0.0.1:19837", ""} {
		if IsLoopbackURL(bad) {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
}

func TestClientRoundTrip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			_ = json.NewEncoder(w).Encode(HealthResponse{OK: true, APIVersion: "1"})
		case "/api/meta":
			_ = json.NewEncoder(w).Encode(MetaResponse{
				Market:    "US",
				Universes: []string{"S&P 500"},
			})
		case "/api/results":
			_ = json.NewEncoder(w).Encode(ResultsResponse{
				Rows: []ResultRow{{Ticker: "TCX", Total: 62, CombinedRating: "GOOD", EntrySignal: true}},
			})
		case "/api/detail/TCX":
			_ = json.NewEncoder(w).Encode(DetailResponse{
				Ticker:         "TCX",
				Reasons:        []string{"Fresh cross"},
				ScoreBreakdown: []ScoreCatItem{{Name: "Trend", Score: 12, Max: 15}},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	cl := NewClient(srv.URL)
	ctx := context.Background()
	h, err := cl.Health(ctx)
	if err != nil || !h.OK {
		t.Fatalf("Health failed: %+v %v", h, err)
	}
	m, err := cl.Meta(ctx, "US")
	if err != nil || m.Market != "US" {
		t.Fatalf("Meta failed: %+v %v", m, err)
	}
	res, err := cl.Results(ctx, "US")
	if err != nil || len(res.Rows) != 1 || res.Rows[0].Ticker != "TCX" {
		t.Fatalf("Results failed: %+v %v", res, err)
	}
	det, err := cl.Detail(ctx, "TCX")
	if err != nil || det.Ticker != "TCX" || len(det.Reasons) != 1 {
		t.Fatalf("Detail failed: %+v %v", det, err)
	}
}

func TestHasFIIDIIAndExtendedEndpoints(t *testing.T) {
	yes := FlexBool(true)
	if (ResultRow{}).HasFIIDII() {
		t.Fatal("empty row must not report FII/DII")
	}
	if !(ResultRow{FIIIsBuying: &yes}).HasFIIDII() {
		t.Fatal("expected FII buying flag to count as FII/DII")
	}
	shRow := ResultRow{Shareholding: map[string]any{"series": map[string]any{"domestic_institutions": []float64{12.1}}}}
	if !shRow.HasFIIDII() {
		t.Fatal("expected shareholding domestic_institutions to count as FII/DII")
	}

	// Verify real Python/numpy payload quirks decode cleanly ("True"/"False" strings & list missing reasons).
	var realRow ResultRow
	raw := []byte(`{"ticker":"AUBN","ma_bullish":"True","close_above_both_ma":"True","above_poc":"True","is_sideways":"False","entry_signal":true,"sell_signal":false,"entry_missing":[],"sell_missing":["bear MAs"]}`)
	if err := json.Unmarshal(raw, &realRow); err != nil {
		t.Fatalf("failed to unmarshal Python-style ResultRow: %v", err)
	}
	if !realRow.MABullish || !realRow.CloseAboveBoth || !realRow.AbovePOC || realRow.IsSideways || !realRow.EntrySignal || len(realRow.SellMissing) != 1 {
		t.Fatalf("unexpected decoded ResultRow: %+v", realRow)
	}

	var news NewsItem
	if err := json.Unmarshal([]byte(`{"title":"Q4 beat","provider":"Reuters","date":"2026-12-01","url":"https://example.com"}`), &news); err != nil {
		t.Fatalf("failed to unmarshal Python-style NewsItem: %v", err)
	}
	if news.Source != "Reuters" || news.Published != "2026-12-01" {
		t.Fatalf("unexpected decoded NewsItem: %+v", news)
	}

	var inst IndiaInstitutionalResponse
	if err := json.Unmarshal([]byte(`{"available":true,"ticker":"INFY","fii_flow":{"20d":12.5,"5d":-3.2},"dii_flow":{"5d":4.1}}`), &inst); err != nil {
		t.Fatalf("failed to unmarshal IndiaInstitutionalResponse: %v", err)
	}
	if inst.FIIFlow["5d"] != -3.2 || inst.DIIFlow["5d"] != 4.1 {
		t.Fatalf("unexpected flow maps: %+v", inst)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/market":
			_ = json.NewEncoder(w).Encode(MarketResponse{Available: true, Market: "US", Label: "S&P 500", Level: 5900})
		case "/api/settings/schema":
			_ = json.NewEncoder(w).Encode(SettingsSchemaResponse{Defaults: map[string]any{"min_score": 50.0}, MATypes: []string{"HMA", "EMA"}})
		case "/api/settings":
			_ = json.NewEncoder(w).Encode(SettingsResponse{Settings: map[string]any{"min_score": 60.0}})
		case "/api/scans":
			_ = json.NewEncoder(w).Encode(ScansResponse{Scans: []map[string]any{{"id": float64(7), "universe": "NIFTY 50"}}})
		case "/api/watchlist/import":
			_ = json.NewEncoder(w).Encode(WatchlistImportResponse{Tickers: []string{"INFY", "TCS"}, Count: 2})
		case "/api/cache/status":
			_ = json.NewEncoder(w).Encode(CacheStatusResponse{Negative: map[string]any{"count": float64(3)}})
		case "/api/news/TCX":
			_ = json.NewEncoder(w).Encode(NewsResponse{Ticker: "TCX", Items: []NewsItem{{Title: "Earnings beat"}}})
		case "/api/research/TCX":
			_ = json.NewEncoder(w).Encode(ResearchResponse{Ticker: "TCX", Results: []map[string]any{{"title": "Note"}}})
		case "/api/india/institutional/INFY":
			_ = json.NewEncoder(w).Encode(IndiaInstitutionalResponse{Available: true, Ticker: "INFY"})
		default:
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
		}
	}))
	defer srv.Close()

	cl := NewClient(srv.URL)
	ctx := context.Background()
	if m, err := cl.Market(ctx, "US"); err != nil || !m.Available {
		t.Fatalf("Market failed: %+v %v", m, err)
	}
	if sc, err := cl.SettingsSchema(ctx); err != nil || len(sc.MATypes) != 2 {
		t.Fatalf("SettingsSchema failed: %+v %v", sc, err)
	}
	if st, err := cl.SaveSettings(ctx, map[string]any{"min_score": 60}); err != nil || st["min_score"] != float64(60) {
		t.Fatalf("SaveSettings failed: %+v %v", st, err)
	}
	if sn, err := cl.Scans(ctx, "IN", 10); err != nil || len(sn.Scans) != 1 {
		t.Fatalf("Scans failed: %+v %v", sn, err)
	}
	if wl, err := cl.WatchlistImport(ctx, "INFY, TCS", 100); err != nil || wl.Count != 2 {
		t.Fatalf("WatchlistImport failed: %+v %v", wl, err)
	}
	if cs, err := cl.CacheStatus(ctx); err != nil || cs.Negative["count"] != float64(3) {
		t.Fatalf("CacheStatus failed: %+v %v", cs, err)
	}
	if err := cl.CacheClear(ctx, "neg"); err != nil {
		t.Fatalf("CacheClear failed: %v", err)
	}
	if nw, err := cl.News(ctx, "TCX"); err != nil || len(nw.Items) != 1 {
		t.Fatalf("News failed: %+v %v", nw, err)
	}
	if rs, err := cl.Research(ctx, "TCX"); err != nil || len(rs.Results) != 1 {
		t.Fatalf("Research failed: %+v %v", rs, err)
	}
	if ii, err := cl.IndiaInstitutional(ctx, "INFY"); err != nil || !ii.Available {
		t.Fatalf("IndiaInstitutional failed: %+v %v", ii, err)
	}
}

func TestResolveRootDirAndFindPython(t *testing.T) {
	root := t.TempDir()
	bridge := filepath.Join(root, "engine_bridge")
	if err := os.MkdirAll(bridge, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bridge, "local_server.py"), []byte("# stub\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "openbar", "work")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HMAXEMA_GO_ROOT", "")
	if got := resolveRootDir(root); got != filepath.Clean(root) {
		t.Fatalf("explicit resolveRootDir = %q, want %q", got, root)
	}
	t.Setenv("HMAXEMA_GO_ROOT", root)
	if got := resolveRootDir(""); got != filepath.Clean(root) {
		t.Fatalf("env resolveRootDir = %q, want %q", got, root)
	}
	t.Setenv("HMAXEMA_GO_ROOT", "")
	t.Chdir(sub)
	if got := resolveRootDir(""); got != filepath.Clean(root) {
		t.Fatalf("cwd walk-up resolveRootDir = %q, want %q", got, root)
	}

	var fakePy string
	if runtime.GOOS == "windows" {
		fakePy = filepath.Join(root, ".venv", "Scripts", "python.exe")
	} else {
		fakePy = filepath.Join(root, ".venv", "bin", "python3")
	}
	if err := os.MkdirAll(filepath.Dir(fakePy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fakePy, []byte(""), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := findPython(root); got != fakePy {
		t.Fatalf("findPython = %q, want %q", got, fakePy)
	}
}
