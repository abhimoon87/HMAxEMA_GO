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
