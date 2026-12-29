"""
Dark theme definition for the HMAxEMA Scanner GUI — Obsidian Terminal.

Neutral obsidian/zinc surfaces so color is reserved strictly for signal
(bullish emerald, bearish coral, amber warnings).

``THEMES`` keeps its mapping shape (name -> color dict) so every consumer
keeps working unchanged; "dark" is the only variant.
"""

THEMES = {
    "dark": {
        # Base surfaces — neutral matte charcoal (matches reference UI)
        "rail_bg": "#262729",
        "main_bg": "#212224",
        "panel_bg": "#28292b",
        # Cards / rows — soft rounded elevation + subtle hairlines
        "card": "#353639",
        "card2": "#434448",
        "border": "#3d3e42",
        "border_light": "#525358",
        "row_alt": "#2a2b2e",
        "row_hover": "#3e3f44",
        # Text — crisp neutral white/gray hierarchy
        "text": "#f4f4f6",
        "text_dim": "#c9cacf",
        "text_faint": "#909299",
        # Accents — violet, electric cyan, indigo, semantic green/amber/red
        "purple": "#9b6bff",
        "pink": "#9b6bff",
        "cyan": "#1ecbff",
        "green": "#2ad18e",
        "lime": "#a3e635",
        "orange": "#f5b841",
        "red": "#f05a5a",
        "blue": "#4653f0",
        "yellow": "#f5b841",
        "neon": "#1ecbff",
        "macd": "#1ecbff",
        "fund": "#f5b841",
        "hero_value": "#f4f4f6",
        # Controls
        "option_bg": "#353639",
        "option_drop": "#28292b",
        "progress_bg": "#4b4c52",
        "progress_fg": "#9b6bff",
        "chip_good": "#223930",
        "chip_bad": "#3d2628",
        "chip_neutral": "#434448",
        # Market strip
        "hero_grad": ["#28292b", "#28292b"],
        "hero_title": "#f4f4f6",
        "hero_sub": "#c9cacf",
        # Flat charcoal canvas
        "bg_radial": "#212224",
        # Text sitting on an accent button
        "on_accent": "#0b1a14",
        # Profile avatar fallback tokens
        "avatar_bg": "#434448",
        "avatar_text": "#f4f4f6",
        "avatar_border": "#525358",
        # Surface gradients
        "grad_surface": ["#353639", "#353639"],
        "grad_header": ["#28292b", "#28292b"],
        # Transparent hero sweep
        "hero_sweep": ["#00000000", "#00000000"],
        # Subtle violet focus glow
        "glow_emerald": "#9b6bff26",
    },
}
THEMES["charcoal"] = THEMES["dark"]
THEMES["obsidian"] = {
    **THEMES["dark"],
    "rail_bg": "#09090b",
    "main_bg": "#0c0e12",
    "panel_bg": "#0f1116",
    "card": "#13161c",
    "card2": "#191d25",
    "border": "#222631",
    "border_light": "#2f3544",
    "row_alt": "#0f1217",
    "row_hover": "#1b2029",
    "green": "#10b981",
    "cyan": "#38bdf8",
    "purple": "#a78bfa",
    "blue": "#6366f1",
    "progress_bg": "#1f242e",
    "bg_radial": "#0c0e12",
    "on_accent": "#052e16",
}
THEMES["midnight"] = {
    **THEMES["dark"],
    "rail_bg": "#0b1120",
    "main_bg": "#0f172a",
    "panel_bg": "#111b31",
    "card": "#1a2540",
    "card2": "#243254",
    "border": "#263554",
    "border_light": "#384c75",
    "row_alt": "#131d35",
    "row_hover": "#223052",
    "green": "#2dd4bf",
    "cyan": "#38bdf8",
    "purple": "#818cf8",
    "blue": "#4f46e5",
    "progress_bg": "#243456",
    "bg_radial": "#0f172a",
    "on_accent": "#06202b",
}
THEMES["forest"] = {
    **THEMES["dark"],
    "rail_bg": "#111715",
    "main_bg": "#151c19",
    "panel_bg": "#19211e",
    "card": "#212b27",
    "card2": "#2b3833",
    "border": "#2b3832",
    "border_light": "#3d4f47",
    "row_alt": "#18201d",
    "row_hover": "#28352f",
    "green": "#34d399",
    "cyan": "#5eead4",
    "purple": "#7fd4b3",
    "blue": "#3f9c88",
    "progress_bg": "#2c3b34",
    "bg_radial": "#151c19",
    "on_accent": "#072219",
}
THEMES["emerald"] = {
    **THEMES["dark"],
    "rail_bg": "#061410",
    "main_bg": "#081b15",
    "panel_bg": "#0b221b",
    "card": "#102e24",
    "card2": "#174032",
    "border": "#1c4a3a",
    "border_light": "#296952",
    "row_alt": "#0a1e18",
    "row_hover": "#163a2e",
    "text": "#ecfdf5",
    "text_dim": "#a7f3d0",
    "text_faint": "#6ca993",
    "purple": "#10b981",
    "pink": "#10b981",
    "cyan": "#2dd4bf",
    "green": "#34d399",
    "lime": "#84cc16",
    "orange": "#fbbf24",
    "red": "#fb7185",
    "blue": "#059669",
    "yellow": "#fbbf24",
    "neon": "#34d399",
    "macd": "#2dd4bf",
    "fund": "#fbbf24",
    "hero_value": "#ecfdf5",
    "option_bg": "#102e24",
    "option_drop": "#0b221b",
    "progress_bg": "#184235",
    "progress_fg": "#10b981",
    "chip_good": "#0f3829",
    "chip_bad": "#3b1c24",
    "chip_neutral": "#174032",
    "hero_grad": ["#0b221b", "#0b221b"],
    "hero_title": "#ecfdf5",
    "hero_sub": "#a7f3d0",
    "bg_radial": "#081b15",
    "on_accent": "#042319",
    "avatar_bg": "#174032",
    "avatar_text": "#ecfdf5",
    "avatar_border": "#296952",
    "grad_surface": ["#102e24", "#102e24"],
    "grad_header": ["#0b221b", "#0b221b"],
    "glow_emerald": "#10b98133",
}
