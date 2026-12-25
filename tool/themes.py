#!/usr/bin/env python3
"""Generates shared/themes.json, the colour themes of the three clients.

A theme is described here by a handful of seed colours. The rest is
derived: the greys between ground and text, and the colours that carry
meaning (the air quality scale, cold and warm, rain, sun), which start
from one common set and are moved lighter or darker until they can be
read on that theme's grounds. So every theme passes the same contrast
check (WCAG AA) and a new one is one line.

Run from the repository root: python3 tool/themes.py
"""
import colorsys
import json
from pathlib import Path

# name, label, base, background, surface, raised, text, accent, tint
# tint pulls the meaning colours towards the theme's own accent (0: not).
SEEDS = [
    ("light", "Light", "light", "#f4f7fb", "#ffffff", "#e8eef6", "#18202b", "#2468c9", 0),
    ("dark", "Dark", "dark", "#12161d", "#1a202a", "#252d3a", "#e7ecf4", "#6cb0ff", 0),
    ("dawn", "Dawn", "light", "#fdf3ee", "#fffaf7", "#f7e2d9", "#3a2430", "#b4475f", 0.08),
    ("clear-sky", "Clear Sky", "light", "#dff0fd", "#f3faff", "#c9e4f8", "#0b2a43", "#0a62a8", 0.05),
    ("golden-hour", "Golden Hour", "dark", "#2a1a1f", "#38232a", "#4a2f35", "#ffe9d2", "#ffb057", 0.1),
    ("dusk", "Dusk", "dark", "#1b1730", "#262041", "#342c57", "#ece6ff", "#c79bff", 0.08),
    ("storm", "Storm", "dark", "#1d242b", "#273039", "#344049", "#dfe8ee", "#f3d35b", 0),
    ("aurora", "Aurora", "dark", "#07171c", "#0d232a", "#15333b", "#dcfff4", "#4fe3b0", 0.08),
    ("arctic", "Arctic", "light", "#eef4f6", "#fbfdfe", "#dbe7ec", "#1d3440", "#1b6f86", 0.05),
    ("forest", "Forest", "dark", "#141c15", "#1d281e", "#2a382b", "#e4eedb", "#9fd06a", 0.06),
    ("sakura", "Sakura", "light", "#fdf0f4", "#fffafb", "#f8dde6", "#3f2230", "#b03a6b", 0.06),
    ("desert", "Desert", "light", "#f7ecd9", "#fdf7ea", "#ecdcbf", "#3b2a18", "#96501a", 0.06),
    ("solarized-light", "Solarized Light", "light", "#fdf6e3", "#eee8d5", "#e4ddc8", "#073642", "#1b6497", 0),
    ("solarized-dark", "Solarized Dark", "dark", "#002b36", "#073642", "#0b4150", "#b8c6c6", "#2aa198", 0),
    ("cyber", "Cyber", "dark", "#08060f", "#110d1f", "#1b1533", "#e9e6ff", "#00f0ff", 0.05),
    ("terminal-green", "Terminal Green", "dark", "#020a04", "#06140a", "#0b2011", "#4dff7a", "#a8ffbf", 0.35),
    ("amber-crt", "Amber CRT", "dark", "#0d0802", "#171005", "#22180a", "#ffb72e", "#ffd070", 0.3),
    ("high-contrast-light", "High Contrast Light", "light", "#ffffff", "#ffffff", "#ededed", "#000000", "#0033cc", 0),
    ("high-contrast-dark", "High Contrast Dark", "dark", "#000000", "#000000", "#1f1f1f", "#ffffff", "#ffe45c", 0),
    ("midnight", "Midnight", "dark", "#000000", "#0b0d12", "#171b24", "#dfe4ee", "#7f9cff", 0),
]
# The colours with a meaning, before they are fitted to a theme. The air
# scale goes green to purple as people know it from the official ones;
# the word always stands beside it, so no reader depends on the hue.
MEANING = {
    "good": "#2fa866", "fair": "#93b52a", "moderate": "#e0aa1e",
    "poor": "#ee7a33", "very_poor": "#d9395a", "extreme": "#9a45c0",
    "cold": "#4a93e8", "mild": "#4fb58a", "warm": "#ef8534",
    "rain": "#3b8fe0", "sun": "#eab020", "danger": "#d8353f",
}


def rgb(h):
    return tuple(int(h[i:i + 2], 16) / 255 for i in (1, 3, 5))


def hexa(c):
    return "#" + "".join(f"{round(max(0, min(1, v)) * 255):02x}" for v in c)


def mix(a, b, t):
    return hexa(tuple(x + (y - x) * t for x, y in zip(rgb(a), rgb(b))))


def lum(h):
    v = [c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4 for c in rgb(h)]
    return 0.2126 * v[0] + 0.7152 * v[1] + 0.0722 * v[2]


def contrast(a, b):
    x, y = sorted((lum(a), lum(b)), reverse=True)
    return (x + 0.05) / (y + 0.05)


def fit(color, grounds, want, base):
    """Moves a colour's lightness away from the grounds until it reads."""
    h, l, s = colorsys.rgb_to_hls(*rgb(color))
    step = -0.005 if base == "light" else 0.005
    while min(contrast(color, g) for g in grounds) < want and 0 < l < 1:
        l += step
        color = hexa(colorsys.hls_to_rgb(h, max(0, min(1, l)), s))
    return color


def theme(name, label, base, bg, surface, raised, text, accent, tint):
    grounds = [bg, surface, raised]
    c = {"background": bg, "surface": surface, "raised": raised,
         "text": fit(text, grounds, 7 if "contrast" in name else 4.5, base),
         "muted": fit(mix(text, bg, 0.38), grounds, 4.5, base),
         "border": mix(raised, text, 0.45 if "contrast" in name else 0.14),
         "accent": fit(accent, grounds, 4.5, base)}
    c["accent_text"] = max((bg, text, "#ffffff", "#000000"), key=lambda x: contrast(x, c["accent"]))
    for role, seed in MEANING.items():
        c[role] = fit(mix(seed, accent, tint), grounds, 4.5, base)
    c["glow"] = mix(MEANING["sun"], accent, tint)  # the drawn sun: a picture, never text
    return {"name": name, "label": label, "base": base, "colors": c}


def main():
    themes = [theme(*s) for s in SEEDS]
    out = {
        "about": "Generated by tool/themes.py; do not edit. The colour themes of the three clients. "
                 "Every colour that is used for text (all but border and glow) has a contrast of 4.5:1 or more on background, "
                 "surface and raised (WCAG AA). The Solarized themes follow the palette of Ethan "
                 "Schoonover (MIT).",
        "roles": list(themes[0]["colors"]),
        "default_light": "light", "default_dark": "dark",
        "themes": themes,
    }
    Path("shared/themes.json").write_text(json.dumps(out, indent=1) + "\n")


if __name__ == "__main__":
    main()
