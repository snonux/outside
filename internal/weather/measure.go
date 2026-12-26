package weather

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// measurement is what the devices nearby add to the air of this hour.
type measurement struct {
	keys       map[string]bool // the pollutants that are measured
	calculated *float64        // the index without them
	source     string          // in words
}

// measure puts what devices measure in the place of what the model
// calculates for this hour, one pollutant at a time: a dust sensor knows
// nothing of ozone, and an index without ozone would call a bad summer
// day good. The hours to come stay calculated, nobody can measure them.
func (b *builder) measure(raw *Raw) {
	stations := slices.DeleteFunc(slices.Clone(raw.Stations), func(s Station) bool {
		return b.now-s.Time > oldest || s.Time-b.now > 600
	})
	chosen := raw.Sources.Station
	silent := chosen != "" && (len(stations) == 0 || stations[0].ID != chosen)
	b.m.keys = map[string]bool{}
	i := b.airNowOrNew(len(stations) > 0)
	if v, ok := b.air.Hourly.at(b.indexVar(""), i); ok {
		v = round(v, 0)
		b.m.calculated = &v
	}
	used := map[string]Station{}
	if i >= 0 {
		for _, p := range health.Pollutants {
			b.measureOne(p.Key, i, stations, used)
		}
	}
	if len(b.m.keys) == 0 {
		b.m.calculated = nil
		b.m.source = calculatedWords(raw, silent)
		return
	}
	b.worstIndex(i)
	b.m.source = b.measuredWords(used)
	if silent {
		b.m.source = "The device you chose is silent right now. " + b.m.source
	}
}

// airNowOrNew is the place of this hour in the air data. When there is
// none but something was measured, it makes one.
func (b *builder) airNowOrNew(make bool) int {
	if i := b.airHour(); i >= 0 || !make {
		return i
	}
	for _, t := range b.f.Hourly["time"] {
		if t != nil && int64(*t) <= b.now && b.now < int64(*t)+3600 {
			if b.air.Hourly == nil {
				b.air.Hourly = series{}
			}
			b.air.Hourly["time"] = append(b.air.Hourly["time"], t)
			return len(b.air.Hourly["time"]) - 1
		}
	}
	return -1
}

func (b *builder) measureOne(key string, i int, stations []Station, used map[string]Station) {
	values := []float64{}
	for _, s := range stations {
		if v, ok := s.Values[key]; ok {
			values = append(values, v)
			used[s.ID] = s
			if b.opt.Pick == "nearest" {
				break // they are in the order of their distance
			}
		}
	}
	if len(values) == 0 {
		return
	}
	v := median(values)
	index, ok := b.scale.index(key, v)
	if !ok {
		return
	}
	b.m.keys[key] = true
	b.air.Hourly.set(key, i, v)
	b.air.Hourly.set(b.indexVar(key), i, index)
}

// worstIndex makes the index anew: it is that of the worst pollutant.
func (b *builder) worstIndex(i int) {
	worst := 0.0
	for _, p := range health.Pollutants {
		worst = math.Max(worst, b.air.Hourly.or0(b.indexVar(p.Key), i))
	}
	b.air.Hourly.set(b.indexVar(""), i, worst)
}

func (s series) set(name string, i int, v float64) {
	for len(s[name]) <= i {
		s[name] = append(s[name], nil)
	}
	s[name][i] = &v
}

// median is the middle value: one broken device does not move it.
func median(values []float64) float64 {
	slices.Sort(values)
	n := len(values)
	return (values[(n-1)/2] + values[n/2]) / 2
}

// calculatedWords also say why nothing was measured, when a source that
// measures was chosen.
func calculatedWords(raw *Raw, silent bool) string {
	c := choice(Sourced.Air, raw.Sources.Air)
	const area = "calculated by a model for the area"
	switch {
	case raw.StationsFail != "":
		return strings.ToUpper(raw.StationsFail[:1]) + raw.StationsFail[1:] + ". Until then this is " + area + "."
	case silent:
		return "The device you chose is silent right now, so this is " + area + "."
	case c.Network != "":
		return "No device nearby reports right now, so this is " + area + "."
	case c.Domain == "cams_europe":
		return "Calculated by the European model for the area, not measured in your street."
	case c.Domain == "cams_global":
		return "Calculated by the global model for the area, not measured in your street."
	}
	return "Calculated by a model for the area, not measured in your street."
}

func (b *builder) measuredWords(used map[string]Station) string {
	names, rest := []string{}, false
	for _, p := range health.Pollutants {
		if b.m.keys[p.Key] {
			names = append(names, p.Label)
		} else if _, ok := b.air.Hourly.at(p.Key, b.airHour()); ok {
			rest = true
		}
	}
	what := names[0]
	if n := len(names); n > 1 {
		what = strings.Join(names[:n-1], ", ") + " and " + names[n-1]
	}
	var far Station
	for _, s := range used {
		if far.ID == "" || s.Km > far.Km || (s.Km == far.Km && s.ID < far.ID) {
			far = s
		}
	}
	network := choice(Sourced.Air, far.Network()).Network
	text := fmt.Sprintf("%s measured %s away by %s (%s).", what, b.distance(far.Km), far.Name, network)
	if len(used) > 1 {
		text = fmt.Sprintf("%s measured: the middle of %d devices within %s (%s).", what, len(used), b.distance(far.Km), network)
		if b.opt.Pick == "nearest" {
			text = fmt.Sprintf("%s measured by the nearest devices, within %s (%s).", what, b.distance(far.Km), network)
		}
	}
	if rest {
		text += " The rest is calculated."
	}
	return text
}

func (b *builder) distance(km float64) string {
	if b.opt.Units == "us" || b.opt.Units == "uk" {
		return fmt.Sprintf("%.1f mi", km*0.621371)
	}
	return fmt.Sprintf("%.1f km", km)
}

// Reading is a station as a map shows it.
type Reading struct {
	Station
	Index *float64 `json:"index"` // nil: nothing known
	Band  string   `json:"band"`
	Text  string   `json:"text"`
	// Scale says whose index it is: for official stations on a map only
	// the US one is known.
	Scale string `json:"scale"`
	Main  string `json:"main"`
}

// ReadingOf puts a station on the scale of the options.
func ReadingOf(s Station, opt Options) Reading {
	r := Reading{Station: s}
	key, scale := scaleOf(opt)
	for _, p := range health.Pollutants {
		v, ok := s.Values[p.Key]
		if !ok {
			continue
		}
		if index, ok := scale.index(p.Key, v); ok && (r.Index == nil || index > *r.Index) {
			r.Index, r.Main = &index, p.Label
		}
	}
	if r.Index == nil && s.US != nil {
		v := *s.US
		r.Index, key, scale = &v, "us", health.US
	}
	r.Scale = key
	if r.Index != nil {
		*r.Index = round(*r.Index, 0)
		band := scale.band(*r.Index)
		r.Band, r.Text = band.Key, band.Label
	}
	return r
}

func scaleOf(opt Options) (string, scale) {
	if opt.Index == "us" || (opt.Index != "eu" && opt.Units == "us") {
		return "us", health.US
	}
	return "eu", health.EU
}
