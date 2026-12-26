// Package weather is what Outside knows about weather and air: it asks
// the services, and turns their numbers into one Report that says things
// in words. The terminal client and the server use it; the Android app
// has the same logic in Dart (outside-android/lib/weather), held to it by
// the golden files in testdata/.
package weather

import (
	"encoding/json"
	"strconv"
	"strings"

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
	// Breaks are the index at some concentrations of each pollutant;
	// "points" are the values of the index.
	Breaks map[string][]float64 `json:"breaks"`
}

// Choice is one of the sources a person can choose from.
type Choice struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	About   string `json:"about"`
	ID      string `json:"id"`      // a weather model's name at Open-Meteo
	Domain  string `json:"domain"`  // an air model's
	Network string `json:"network"` // who measures; empty: calculated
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
	// Sourced is what there is to choose from; the first is the default.
	Sourced struct {
		Models []Choice `json:"models"`
		Air    []Choice `json:"air"`
		Picks  []Choice `json:"picks"`
	}
	sensorTypes string // of Sensor.Community, for its address
	waqiPoints  []float64
	waqiParts   = map[string]named{} // by aqicn.org's name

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
	mustParse(shared.Sources, &Sourced)
	var s struct {
		Types []string                   `json:"sensor_types"`
		WAQI  map[string]json.RawMessage `json:"waqi"`
	}
	mustParse(shared.Sources, &s)
	sensorTypes = strings.Join(s.Types, ",")
	for name, part := range s.WAQI {
		if name == "points" {
			mustParse(part, &waqiPoints)
			continue
		}
		var n named
		mustParse(part, &n)
		waqiParts[name] = n
	}
}

// Keys are the names of the choices, for settings.
func Keys(list []Choice) []string {
	keys := []string{}
	for _, c := range list {
		keys = append(keys, c.Key)
	}
	return keys
}

// choice is the one with a key; an unknown key is the default.
func choice(list []Choice, key string) Choice {
	for _, c := range list {
		if c.Key == key {
			return c
		}
	}
	return list[0]
}

// between reads a table of points: from says where v lies, to what it is
// there. Beyond the last point it goes on as steeply as before.
func between(from, to []float64, v float64) float64 {
	i := 0
	for i < len(from)-2 && v > from[i+1] {
		i++
	}
	return to[i] + (to[i+1]-to[i])*(v-from[i])/(from[i+1]-from[i])
}

// index is a concentration on the scale.
func (s scale) index(pollutant string, v float64) (float64, bool) {
	from := s.Breaks[pollutant]
	if len(from) == 0 || v < 0 {
		return 0, false
	}
	return between(from, s.Breaks["points"], v), true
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
