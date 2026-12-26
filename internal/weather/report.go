package weather

import (
	"encoding/json"
	"errors"
	"math"
	"time"
	_ "time/tzdata" // a container or a phone-sized system may have no zone files
)

// Options are the choices that change what a report says.
type Options struct {
	Units     string // metric, metric-ms, uk, us
	Index     string // auto, eu, us
	Sensitive bool   // advice for people whom bad air reaches first
	Pick      string // which of the devices nearby counts: median, nearest
}

// Report is everything a screen shows about one place, in the units
// asked for and, where it can be, in words. It is the JSON the server
// sends the web page and `outside show --json` prints.
type Report struct {
	Fetched   int64    `json:"fetched"`
	Now       int64    `json:"now"`
	Zone      string   `json:"zone"`
	Clock     int      `json:"clock"` // 24 or 12
	Units     Units    `json:"units"`
	Current   Hour     `json:"current"`
	Headline  string   `json:"headline"`
	Soon      Soon     `json:"soon"`
	Yesterday string   `json:"yesterday"`
	Best      Window   `json:"best"`
	NowIndex  int      `json:"now_index"` // the current hour in Hours
	Hours     []Hour   `json:"hours"`
	Days      []Day    `json:"days"`
	Air       *Air     `json:"air"` // nil: no data
	Pollen    []Pollen `json:"pollen"`
	Moon      Moon     `json:"moon"`
	Alerts    []Alert  `json:"alerts"`
	Model     string   `json:"model"`     // the weather model chosen; empty: automatic
	AlertsOK  bool     `json:"alerts_ok"` // false: could not be asked, which is not "none"
}

// Units are the signs that stand behind the numbers.
type Units struct {
	Temp       string `json:"temp"`
	Wind       string `json:"wind"`
	Rain       string `json:"rain"`
	Snow       string `json:"snow"`
	Visibility string `json:"visibility"`
}

// Hour is one hour, and also the present moment.
type Hour struct {
	Time       int64    `json:"time"`
	Temp       float64  `json:"temp"`
	Feels      float64  `json:"feels"`
	Humidity   float64  `json:"humidity"`
	Dew        float64  `json:"dew"`
	Prob       float64  `json:"prob"`
	Rain       float64  `json:"rain"`
	Snow       float64  `json:"snow"`
	Code       int      `json:"code"`
	Text       string   `json:"text"`
	Icon       string   `json:"icon"`
	Day        bool     `json:"day"`
	Cloud      float64  `json:"cloud"`
	Pressure   float64  `json:"pressure"`
	Visibility float64  `json:"visibility"`
	Wind       float64  `json:"wind"`
	Gust       float64  `json:"gust"`
	Degrees    float64  `json:"degrees"` // where the wind comes from
	Compass    string   `json:"compass"`
	UV         float64  `json:"uv"`
	Air        *float64 `json:"air"` // the index of the chosen scale
	AirBand    string   `json:"air_band,omitempty"`
}

// Day is one day of the forecast.
type Day struct {
	Time    int64    `json:"time"` // its midnight
	Date    string   `json:"date"` // 2026-12-25
	Name    string   `json:"name"` // Today, Tomorrow, Sunday
	Max     float64  `json:"max"`
	Min     float64  `json:"min"`
	Code    int      `json:"code"`
	Text    string   `json:"text"`
	Icon    string   `json:"icon"`
	Prob    float64  `json:"prob"`
	Rain    float64  `json:"rain"`
	Snow    float64  `json:"snow"`
	Wind    float64  `json:"wind"`
	Gust    float64  `json:"gust"`
	UV      float64  `json:"uv"`
	UVText  string   `json:"uv_text"`
	UVBand  string   `json:"uv_band"`
	Sunrise int64    `json:"sunrise"` // 0: the sun does not rise
	Sunset  int64    `json:"sunset"`
	Air     *float64 `json:"air"` // the worst hour
	AirText string   `json:"air_text,omitempty"`
	AirBand string   `json:"air_band,omitempty"`
}

// Soon is the rain of the next two hours in steps of 15 minutes.
type Soon struct {
	Text string    `json:"text"` // empty: nothing changes
	Rain []float64 `json:"rain"` // mm per step, in the unit chosen
}

// Window is a stretch of time worth knowing.
type Window struct {
	From int64  `json:"from"` // 0: none
	To   int64  `json:"to"`
	Text string `json:"text"`
}

// Air is the air right now.
type Air struct {
	Scale      string      `json:"scale"` // eu or us
	ScaleLabel string      `json:"scale_label"`
	Index      float64     `json:"index"`
	Band       string      `json:"band"` // key of the colour
	Text       string      `json:"text"`
	Main       string      `json:"main"` // what it is mostly made of; empty when the air is good
	Advice     string      `json:"advice"`
	Cleanest   string      `json:"cleanest"` // empty: it stays about the same
	Pollutants []Pollutant `json:"pollutants"`
	// Source says in words where the numbers are from. Calculated is
	// what the model says when Index is from a device.
	Source     string   `json:"source"`
	Measured   bool     `json:"measured"`
	Calculated *float64 `json:"calculated"`
}

// Pollutant is one part of the air.
type Pollutant struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	About string  `json:"about"`
	Value float64 `json:"value"` // µg/m³
	Index float64 `json:"index"`
	Band  string  `json:"band"`
	Text  string  `json:"text"`
	// Measured by a device, not calculated.
	Measured bool `json:"measured"`
}

// Pollen is one plant's pollen today.
type Pollen struct {
	Label string  `json:"label"`
	Value float64 `json:"value"` // grains/m³, the day's mean
	Level int     `json:"level"` // 0 to 4; -1: there are no classes for it
	Text  string  `json:"text"`
	Band  string  `json:"band"`
}

// Moon is the moon's phase.
type Moon struct {
	Phase float64 `json:"phase"` // 0 new, 0.5 full
	Text  string  `json:"text"`
}

// series is a block of parallel lists, with holes where a model has no
// value.
type series map[string][]*float64

func (s series) at(name string, i int) (float64, bool) {
	list := s[name]
	if i < 0 || i >= len(list) || list[i] == nil {
		return 0, false
	}
	return *list[i], true
}

func (s series) or0(name string, i int) float64 {
	v, _ := s.at(name, i)
	return v
}

type block struct {
	Zone     string             `json:"timezone"`
	Offset   int                `json:"utc_offset_seconds"`
	Current  map[string]float64 `json:"current"`
	Hourly   series             `json:"hourly"`
	Daily    series             `json:"daily"`
	Quarters series             `json:"minutely_15"`
}

// builder holds what the parts of a report need from each other.
type builder struct {
	opt   Options
	now   int64
	loc   *time.Location
	f     block
	air   block
	scale scale
	key   string // eu or us
	r     *Report
	m     measurement
	// metric are the hours before units, for the rules.
	metric []Hour
}

// ErrExpired says that what is kept is too old to say anything about now.
var ErrExpired = errors.New("the saved forecast is too old")

// Build makes the report of a place for a moment.
func Build(raw *Raw, now time.Time, opt Options) (*Report, error) {
	b := &builder{opt: opt, now: now.Unix()}
	if err := json.Unmarshal(raw.Forecast, &b.f); err != nil {
		return nil, errors.New("the forecast cannot be read")
	}
	if len(raw.Air) > 0 {
		if err := json.Unmarshal(raw.Air, &b.air); err != nil {
			b.air = block{}
		}
	}
	loc, err := time.LoadLocation(b.f.Zone)
	if err != nil || b.f.Zone == "" {
		loc = time.FixedZone(b.f.Zone, b.f.Offset)
	}
	b.loc = loc
	b.key, b.scale = scaleOf(opt)
	b.r = &Report{Fetched: raw.Fetched, Now: b.now, Zone: b.f.Zone, Clock: 24, Units: unitsOf(opt.Units),
		Alerts: currentAlerts(raw.Alerts, b.now), AlertsOK: raw.AlertsOK, Moon: moonAt(b.now)}
	if c := choice(Sourced.Models, raw.Sources.Model); c.ID != "" {
		b.r.Model = c.Label
	}
	if opt.Units == "us" {
		b.r.Clock = 12
	}
	b.measure(raw)
	if !b.hours() {
		return nil, ErrExpired
	}
	b.current(raw.Fetched)
	b.days()
	b.airNow()
	b.pollen()
	b.words()
	b.convert()
	return b.r, nil
}

func (b *builder) time(unix int64) time.Time { return time.Unix(unix, 0).In(b.loc) }

// date is the day a midnight of the service belongs to. Its midnights
// follow the clock of today, so after a change of the clocks they can be
// an hour off; three hours later is the right day in any case.
func (b *builder) date(midnight int64) string {
	return b.time(midnight + 3*3600).Format("2006-01-02")
}

// hours fills the hours from today's first on. It is false when the
// current hour is not among them.
func (b *builder) hours() bool {
	today := b.time(b.now).Format("2006-01-02")
	air := map[int64]int{}
	for i, t := range b.air.Hourly["time"] {
		if t != nil {
			air[int64(*t)] = i
		}
	}
	b.r.NowIndex = -1
	h := b.f.Hourly
	for i, t := range h["time"] {
		if t == nil {
			continue
		}
		at := int64(*t)
		if b.time(at).Format("2006-01-02") < today {
			continue
		}
		if _, ok := h.at("temperature_2m", i); !ok {
			continue
		}
		hour := b.hour(at, func(name string) float64 { return h.or0(name, during(h, name, i)) })
		if j, ok := air[at]; ok {
			if v, ok := b.air.Hourly.at(b.indexVar(""), j); ok {
				v = round(v, 0)
				hour.Air, hour.AirBand = &v, b.scale.band(v).Key
			}
		}
		if at <= b.now && b.now < at+3600 {
			b.r.NowIndex = len(b.metric)
		}
		b.metric = append(b.metric, hour)
	}
	return b.r.NowIndex >= 0
}

// during is where the value of a name for the hour that begins at i is.
// The service says temperature, wind and the like for the moment itself,
// but rain and what goes with it for the hour that ends at it: the rain
// from 14 to 15 o'clock stands at 15. The weather code is made from that
// rain, so it goes along.
func during(h series, name string, i int) int {
	switch name {
	case "precipitation", "precipitation_probability", "snowfall", "weather_code", "wind_gusts_10m", "uv_index":
		if _, ok := h.at(name, i+1); ok {
			return i + 1
		}
	}
	return i
}

func (b *builder) hour(at int64, get func(string) float64) Hour {
	code := int(get("weather_code"))
	c := CodeFor(code)
	return Hour{Time: at, Temp: get("temperature_2m"), Feels: get("apparent_temperature"),
		Humidity: get("relative_humidity_2m"), Dew: get("dew_point_2m"),
		Prob: get("precipitation_probability"), Rain: get("precipitation"), Snow: get("snowfall"),
		Code: code, Text: c.Text, Icon: c.Icon, Day: get("is_day") > 0, Cloud: get("cloud_cover"),
		Pressure: get("pressure_msl"), Visibility: get("visibility"),
		Wind: get("wind_speed_10m"), Gust: get("wind_gusts_10m"),
		Degrees: get("wind_direction_10m"), Compass: compass(get("wind_direction_10m")), UV: get("uv_index")}
}

// current is what the service said about the moment, as long as that is
// about this hour; later it is the forecast for the hour it is now.
func (b *builder) current(fetched int64) {
	hour := b.metric[b.r.NowIndex]
	b.r.Current = hour
	b.r.Current.Time = b.now
	c := b.f.Current
	if _, ok := c["temperature_2m"]; !ok || b.now-fetched > 3600 {
		return
	}
	now := b.hour(b.now, func(name string) float64 { return c[name] })
	// What the moment has no value for comes from its hour. The rain of
	// "current" is what fell in the last 15 minutes: here it is a rate.
	now.Rain *= 4
	now.Dew, now.Prob, now.Snow = hour.Dew, hour.Prob, hour.Snow
	now.Visibility, now.UV = hour.Visibility, hour.UV
	now.Air, now.AirBand = hour.Air, hour.AirBand
	b.r.Current = now
}

func (b *builder) days() {
	d := b.f.Daily
	today := b.time(b.now).Format("2006-01-02")
	tomorrow := b.time(b.now).AddDate(0, 0, 1).Format("2006-01-02")
	b.r.Days = []Day{}
	yesterday, known := 0.0, false
	for i, t := range d["time"] {
		if t == nil {
			continue
		}
		at := int64(*t)
		date := b.date(at)
		top, ok := d.at("temperature_2m_max", i)
		if !ok {
			continue
		}
		if date < today {
			yesterday, known = top, true
			continue
		}
		code := int(d.or0("weather_code", i))
		uv := round(d.or0("uv_index_max", i), 0)
		day := Day{Time: at, Date: date, Name: b.time(at + 3*3600).Weekday().String(), Max: top, Min: d.or0("temperature_2m_min", i),
			Code: code, Text: CodeFor(code).Text, Icon: CodeFor(code).Icon,
			Prob: d.or0("precipitation_probability_max", i), Rain: d.or0("precipitation_sum", i), Snow: d.or0("snowfall_sum", i),
			Wind: d.or0("wind_speed_10m_max", i), Gust: d.or0("wind_gusts_10m_max", i),
			UV: uv, UVText: uvFor(uv).Label, UVBand: uvFor(uv).Color,
			Sunrise: int64(d.or0("sunrise", i)), Sunset: int64(d.or0("sunset", i))}
		switch date {
		case today:
			day.Name = "Today"
			if known {
				b.r.Yesterday = comparedTo(top-yesterday, b.opt.Units)
			}
		case tomorrow:
			day.Name = "Tomorrow"
		}
		b.dayAir(&day)
		b.r.Days = append(b.r.Days, day)
	}
}

// dayAir is the worst hour of a day's air.
func (b *builder) dayAir(day *Day) {
	for _, h := range b.metric {
		if h.Air != nil && b.time(h.Time).Format("2006-01-02") == day.Date && (day.Air == nil || *h.Air > *day.Air) {
			v := *h.Air
			day.Air = &v
		}
	}
	if day.Air != nil {
		band := b.scale.band(*day.Air)
		day.AirText, day.AirBand = band.Label, band.Key
	}
}

// indexVar is the service's name of the index, or of one pollutant's.
func (b *builder) indexVar(pollutant string) string {
	name := "european_aqi"
	if b.key == "us" {
		name = "us_aqi"
	}
	if pollutant != "" {
		name += "_" + pollutant
	}
	return name
}

func (b *builder) airHour() int {
	for i, t := range b.air.Hourly["time"] {
		if t != nil && int64(*t) <= b.now && b.now < int64(*t)+3600 {
			return i
		}
	}
	return -1
}

func (b *builder) airNow() {
	i := b.airHour()
	index, ok := b.air.Hourly.at(b.indexVar(""), i)
	if !ok {
		return
	}
	index = round(index, 0)
	band := b.scale.band(index)
	air := &Air{Scale: b.key, ScaleLabel: b.scale.Label, Index: index, Band: band.Key, Text: band.Label,
		Advice: band.Advice, Pollutants: []Pollutant{}}
	if b.opt.Sensitive {
		air.Advice = band.Sensitive
	}
	worst := -1.0
	for _, p := range health.Pollutants {
		value, ok := b.air.Hourly.at(p.Key, i)
		sub, ok2 := b.air.Hourly.at(b.indexVar(p.Key), i)
		if !ok || !ok2 {
			continue
		}
		sub = round(sub, 0)
		pb := b.scale.band(sub)
		air.Pollutants = append(air.Pollutants, Pollutant{p.Key, p.Label, p.About, round(value, 1), sub, pb.Key, pb.Label, b.m.keys[p.Key]})
		// The main one is the highest index, never the most micrograms:
		// the same weight of dust and of ozone are not the same thing.
		if sub > worst {
			worst = sub
			air.Main = p.Label
		}
	}
	if band.Key == "good" {
		air.Main = ""
	}
	air.Cleanest = b.cleanest()
	air.Source, air.Measured, air.Calculated = b.m.source, len(b.m.keys) > 0, b.m.calculated
	b.r.Air = air
}

// pollen is today's mean for each plant: the classes are made for it.
func (b *builder) pollen() {
	b.r.Pollen = []Pollen{}
	today := b.time(b.now).Format("2006-01-02")
	for _, p := range health.Pollen.Types {
		sum, n := 0.0, 0
		for i, t := range b.air.Hourly["time"] {
			if t == nil || b.time(int64(*t)).Format("2006-01-02") != today {
				continue
			}
			if v, ok := b.air.Hourly.at(p.Key, i); ok {
				sum += v
				n++
			}
		}
		if n == 0 {
			continue // no data is not "no pollen"
		}
		mean := round(sum/float64(n), 0)
		level := 0
		for _, from := range p.From {
			if mean >= from {
				level++
			}
		}
		out := Pollen{Label: p.Label, Value: mean, Level: level}
		if len(p.From) == 0 && mean > 0 {
			out.Level = -1
		} else {
			out.Text, out.Band = health.Pollen.Levels[level], health.Pollen.Colors[level]
		}
		b.r.Pollen = append(b.r.Pollen, out)
	}
}

func unitsOf(system string) Units {
	switch system {
	case "metric-ms":
		return Units{"°C", "m/s", "mm", "cm", "km"}
	case "uk":
		return Units{"°C", "mph", "mm", "cm", "mi"}
	case "us":
		return Units{"°F", "mph", "in", "in", "mi"}
	}
	return Units{"°C", "km/h", "mm", "cm", "km"}
}

// convert turns the numbers into the chosen units, last, so that every
// rule above is written once, in metric.
func (b *builder) convert() {
	u := b.r.Units
	temp := func(c float64) float64 {
		if u.Temp == "°F" {
			c = c*9/5 + 32
		}
		return round(c, 1)
	}
	wind := func(kmh float64) float64 {
		switch u.Wind {
		case "m/s":
			return round(kmh/3.6, 1)
		case "mph":
			return round(kmh/1.609344, 0)
		}
		return round(kmh, 0)
	}
	rain := func(mm float64) float64 {
		if u.Rain == "in" {
			return round(mm/25.4, 2)
		}
		return round(mm, 1)
	}
	snow := func(cm float64) float64 {
		if u.Snow == "in" {
			cm /= 2.54
		}
		return round(cm, 1)
	}
	see := func(m float64) float64 {
		if u.Visibility == "mi" {
			return round(m/1609.344, 0)
		}
		return round(m/1000, 0)
	}
	hour := func(h Hour) Hour {
		h.Temp, h.Feels, h.Dew = temp(h.Temp), temp(h.Feels), temp(h.Dew)
		h.Wind, h.Gust = wind(h.Wind), wind(h.Gust)
		h.Rain, h.Snow, h.Visibility = rain(h.Rain), snow(h.Snow), see(h.Visibility)
		h.Pressure, h.UV = round(h.Pressure, 0), round(h.UV, 0)
		return h
	}
	b.r.Current = hour(b.r.Current)
	b.r.Hours = make([]Hour, len(b.metric))
	for i, h := range b.metric {
		b.r.Hours[i] = hour(h)
	}
	for i := range b.r.Days {
		d := &b.r.Days[i]
		d.Max, d.Min = temp(d.Max), temp(d.Min)
		d.Wind, d.Gust = wind(d.Wind), wind(d.Gust)
		d.Rain, d.Snow = rain(d.Rain), snow(d.Snow)
	}
	for i := range b.r.Soon.Rain {
		b.r.Soon.Rain[i] = rain(b.r.Soon.Rain[i])
	}
}

func round(v float64, digits int) float64 {
	p := math.Pow10(digits)
	return math.Round(v*p)/p + 0 // + 0: never "-0"
}

func compass(degrees float64) string {
	names := []string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}
	return names[int(math.Round(degrees/45))%8]
}

// moonAt counts from a new moon (6 January 2000, 18:14 UTC); good to
// about half a day, which is what a picture of the moon needs.
func moonAt(now int64) Moon {
	const month = 29.530588853
	p := math.Mod(float64(now-947182440)/86400/month, 1)
	names := []string{"New moon", "Waxing crescent", "First quarter", "Waxing gibbous",
		"Full moon", "Waning gibbous", "Last quarter", "Waning crescent"}
	return Moon{Phase: round(p, 2), Text: names[int(math.Round(p*8))%8]}
}
