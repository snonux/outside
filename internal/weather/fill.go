package weather

import (
	"encoding/json"
	"errors"
)

// answer is what Open-Meteo sends, with the holes kept as holes.
type answer struct {
	Zone     string              `json:"timezone"`
	Offset   int                 `json:"utc_offset_seconds"`
	Current  map[string]*float64 `json:"current,omitempty"`
	Hourly   series              `json:"hourly,omitempty"`
	Daily    series              `json:"daily,omitempty"`
	Quarters series              `json:"minutely_15,omitempty"`
}

// fill closes the gaps of one answer with the values another has for the
// same moments.
func fill(chosen, auto json.RawMessage) (json.RawMessage, error) {
	var a, b answer
	if json.Unmarshal(chosen, &a) != nil || json.Unmarshal(auto, &b) != nil {
		return nil, errors.New("the weather service sent something unreadable")
	}
	if a.Current == nil {
		a.Current = map[string]*float64{}
	}
	for name, v := range b.Current {
		if a.Current[name] == nil {
			a.Current[name] = v
		}
	}
	a.Hourly, a.Daily, a.Quarters = a.Hourly.filled(b.Hourly), a.Daily.filled(b.Daily), a.Quarters.filled(b.Quarters)
	return json.Marshal(a)
}

func (s series) filled(other series) series {
	if len(s["time"]) == 0 {
		return other
	}
	at := map[float64]int{}
	for i, t := range other["time"] {
		if t != nil {
			at[*t] = i
		}
	}
	for name, values := range other {
		for i, t := range s["time"] {
			if len(s[name]) < len(s["time"]) {
				s[name] = append(s[name], make([]*float64, len(s["time"])-len(s[name]))...)
			}
			if t == nil || s[name][i] != nil {
				continue
			}
			if j, ok := at[*t]; ok && j < len(values) {
				s[name][i] = values[j]
			}
		}
	}
	return s
}
