// Package weather is what Outside knows about weather and air: it asks
// the services, and turns their numbers into one Report that says things
// in words. The terminal client and the server use it; the Android app
// has the same logic in Dart (outside-android/lib/weather), held to it by
// the golden files in testdata/.
package weather

import (
	"encoding/json"
	"strconv"

	"git.buetow.org/outside/shared"
)

// Code is one WMO weather code in words.
type Code struct {
	Text string `json:"text"`
	Icon string `json:"icon"`
	Wet  string `json:"wet"`
	Rank int    `json:"rank"`
}

// Band is one step of an air quality index.
type Band struct {
	Key       string  `json:"key"`
	Label     string  `json:"label"`
	Top       float64 `json:"top"`
	Advice    string  `json:"advice"`
	Sensitive string  `json:"sensitive"`
}

type scale struct {
	Label          string  `json:"label"`
	Bands          []Band  `json:"bands"`
	Alert          float64 `json:"alert"`
	AlertSensitive float64 `json:"alert_sensitive"`
}

type named struct {
	Key   string    `json:"key"`
	Label string    `json:"label"`
	About string    `json:"about"`
	From  []float64 `json:"from"`
}

type uvBand struct {
	Label  string  `json:"label"`
	Color  string  `json:"color"`
	Top    float64 `json:"top"`
	Advice string  `json:"advice"`
}

var (
	codes  map[string]Code
	health struct {
		EU         scale   `json:"eu"`
		US         scale   `json:"us"`
		Pollutants []named `json:"pollutants"`
		Pollen     struct {
			Levels []string `json:"levels"`
			Colors []string `json:"colors"`
			Types  []named  `json:"types"`
		} `json:"pollen"`
		UV []uvBand `json:"uv"`
	}
)

func init() {
	var c struct {
		Codes map[string]Code `json:"codes"`
	}
	mustParse(shared.Codes, &c)
	codes = c.Codes
	mustParse(shared.Health, &health)
}

// mustParse reads an embedded file; a broken one is a broken build.
func mustParse(data []byte, into any) {
	if err := json.Unmarshal(data, into); err != nil {
		panic(err)
	}
}

// CodeFor is a weather code in words; an unknown one says so.
func CodeFor(code int) Code {
	if c, ok := codes[strconv.Itoa(code)]; ok {
		return c
	}
	return Code{Text: "Unknown", Icon: "cloud"}
}

func (s scale) band(index float64) Band {
	for _, b := range s.Bands {
		if index <= b.Top {
			return b
		}
	}
	return s.Bands[len(s.Bands)-1]
}

func uvFor(index float64) uvBand {
	for _, b := range health.UV {
		if round(index, 0) <= b.Top {
			return b
		}
	}
	return health.UV[len(health.UV)-1]
}
