package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"git.buetow.org/outside/internal/themes"
)

// paint makes the styles of a theme.
type paint struct{ theme themes.Theme }

func (p paint) color(role string) lipgloss.Color { return lipgloss.Color(p.theme.Colors[role]) }

// on is text in a role's colour on the theme's ground. Every cell of the
// screen gets a ground, or the terminal's own would show between words.
func (p paint) on(role string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(p.color(role)).Background(p.color("background"))
}

func (p paint) text(s string) string   { return p.on("text").Render(s) }
func (p paint) muted(s string) string  { return p.on("muted").Render(s) }
func (p paint) accent(s string) string { return p.on("accent").Bold(true).Render(s) }
func (p paint) bold(s string) string   { return p.on("text").Bold(true).Render(s) }

// picked is the cursor.
func (p paint) picked() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(p.color("accent_text")).Background(p.color("accent")).Bold(true)
}

// warmth is the colour of a temperature in °C.
func (p paint) warmth(c float64) string {
	switch {
	case c < 8:
		return "cold"
	case c < 22:
		return "mild"
	}
	return "warm"
}

// glyphs are one cell wide in every font that has them; most emoji are
// two in some terminals and one in others.
var glyphs = map[string]string{"sun": "☀", "part": "◐", "cloud": "☁", "fog": "≡", "drizzle": "∴", "rain": "☂", "ice": "✱", "snow": "❄", "storm": "ϟ"}

func glyph(icon string, day bool) string {
	if icon == "sun" && !day {
		return "☾"
	}
	return glyphs[icon]
}

func (p paint) icon(icon string, day bool) lipgloss.Style {
	role := map[string]string{"sun": "sun", "part": "sun", "drizzle": "rain", "rain": "rain", "ice": "cold", "snow": "cold", "storm": "danger"}[icon]
	if role == "" || (icon == "sun" && !day) {
		role = "muted"
	}
	return p.on(role)
}

// width is how many cells a styled string takes.
func width(s string) int { return ansi.StringWidth(s) }

// fit cuts or fills a styled string to exactly n cells.
func (p paint) fit(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if width(s) > n {
		s = ansi.Truncate(s, n, "…")
	}
	return s + p.on("text").Render(strings.Repeat(" ", n-width(s)))
}

// wrap breaks plain text into lines of n cells.
func wrap(s string, n int) []string {
	if n < 1 {
		return nil
	}
	return strings.Split(ansi.Wrap(s, n, ""), "\n")
}

// blocks are bars of eight heights.
var blocks = []rune(" ▁▂▃▄▅▆▇█")

func block(share float64) string {
	i := int(share*8 + 0.5)
	return string(blocks[min(max(i, 0), 8)])
}
