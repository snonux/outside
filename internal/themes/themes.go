// Package themes reads the colour themes (shared/themes.json).
package themes

import (
	"encoding/json"
	"strings"

	"git.buetow.org/outside/shared"
)

// Theme is one set of colours: a hex value per role.
type Theme struct {
	Name   string            `json:"name"`
	Label  string            `json:"label"`
	Base   string            `json:"base"` // light or dark
	Colors map[string]string `json:"colors"`
}

var table struct {
	Light  string  `json:"default_light"`
	Dark   string  `json:"default_dark"`
	Themes []Theme `json:"themes"`
}

func init() {
	if err := json.Unmarshal(shared.Themes, &table); err != nil {
		panic(err)
	}
}

// System is the name of "as the terminal is": light or dark.
const System = "system"

// All are the themes in the order they are offered.
func All() []Theme { return table.Themes }

// Names are what can be chosen.
func Names() []string {
	out := []string{System}
	for _, t := range table.Themes {
		out = append(out, t.Name)
	}
	return out
}

// Find is a theme by its name; "system" or nothing depends on the
// ground the screen has.
func Find(name string, dark bool) (Theme, bool) {
	name = strings.ToLower(strings.TrimSpace(name))
	system := name == "" || name == System
	if system {
		name = table.Light
		if dark {
			name = table.Dark
		}
	}
	for _, t := range table.Themes {
		if t.Name == name {
			return t, true
		}
	}
	return Theme{}, false
}
