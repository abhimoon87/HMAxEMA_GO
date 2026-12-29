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
THEMES["aqua"] = {
    **THEMES["dark"],
    "rail_bg": "#d7f6f2",
    "main_bg": "#e7faf8",
    "panel_bg": "#dff8f5",
    "card": "#ffffff",
    "card2": "#c9f2ed",
    "border": "#b8e8e2",
    "border_light": "#8fd8d0",
    "row_alt": "#f1fcfb",
    "row_hover": "#d6f5f1",
    "text": "#0b2c32",
    "text_dim": "#24555e",
    "text_faint": "#4d7d86",
    "purple": "#00a6b8",
    "pink": "#00a6b8",
    "cyan": "#0097a7",
    "green": "#00a896",
    "lime": "#0d9488",
    "orange": "#c97b00",
    "red": "#d63851",
    "blue": "#0277bd",
    "yellow": "#c97b00",
    "neon": "#00a6b8",
    "macd": "#0097a7",
    "fund": "#c97b00",
    "hero_value": "#0b2c32",
    "option_bg": "#ffffff",
    "option_drop": "#ffffff",
    "progress_bg": "#cceae6",
    "progress_fg": "#00a6b8",
    "chip_good": "#d3f6f1",
    "chip_bad": "#fce8ec",
    "chip_neutral": "#c9f2ed",
    "hero_grad": ["#dff8f5", "#dff8f5"],
    "hero_title": "#0b2c32",
    "hero_sub": "#24555e",
    "bg_radial": "#e7faf8",
    "on_accent": "#ffffff",
    "avatar_bg": "#c9f2ed",
    "avatar_text": "#0b2c32",
    "avatar_border": "#8fd8d0",
    "grad_surface": ["#ffffff", "#ffffff"],
    "grad_header": ["#dff8f5", "#dff8f5"],
    "glow_emerald": "#00a6b826",
}
