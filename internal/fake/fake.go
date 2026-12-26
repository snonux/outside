// Package fake is a stand-in for the weather services: the same answers
// in the same form, made up from the place and the time. The tests, the
// screenshots and a day of development without the network use it.
package fake

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Place is one the fake search knows.
type Place struct {
	Name, Region, Country, Zone string
	Lat, Lon                    float64
	Mean                        float64 // temperature of the day
	Wet                         float64 // 0 dry to 1
	Dust                        float64 // factor of the pollution
}

// Places are spread over climates, so that every screen has something.
var Places = []Place{
	{"Sofia", "Sofia-Capital", "Bulgaria", "Europe/Sofia", 42.70, 23.32, 17, 0.55, 1.6},
	{"London", "England", "United Kingdom", "Europe/London", 51.51, -0.13, 13, 0.8, 0.9},
	{"Reykjavik", "Capital Region", "Iceland", "Atlantic/Reykjavik", 64.15, -21.94, 0, 0.7, 0.3},
	{"Lisbon", "Lisbon District", "Portugal", "Europe/Lisbon", 38.72, -9.14, 23, 0.1, 0.7},
	{"Delhi", "Delhi", "India", "Asia/Kolkata", 28.65, 77.23, 31, 0.05, 5},
	{"New York", "New York", "United States", "America/New_York", 40.71, -74.01, 19, 0.4, 1.1},
	{"Tokyo", "Tokyo", "Japan", "Asia/Tokyo", 35.69, 139.69, 21, 0.45, 1},
}

// Streets are the answers of the fake address search: one far enough
// from the town to be a place of its own, one that is not.
var Streets = []map[string]any{
	{"name": "Lozenets", "lat": "42.6734543", "lon": "23.3256852", "display_name": "Lozenets, Sofia, Bulgaria",
		"address": map[string]string{"suburb": "Lozenets", "city": "Sofia", "country": "Bulgaria"}},
	{"name": "", "lat": "42.6961", "lon": "23.3214", "display_name": "15, Vitosha Boulevard, Centre, Sofia, Bulgaria",
		"address": map[string]string{"house_number": "15", "road": "Vitosha Boulevard", "suburb": "Centre", "city": "Sofia", "country": "Bulgaria"}},
}

func near(lat, lon float64) Place {
	best, d := Places[0], math.Inf(1)
	for _, p := range Places {
		if v := math.Hypot(p.Lat-lat, p.Lon-lon); v < d {
			best, d = p, v
		}
	}
	return best
}

// wave is a repeatable wiggle between -1 and 1.
func wave(t float64, seed float64) float64 {
	return (math.Sin(t*0.7+seed) + math.Sin(t*0.31+seed*2.3) + math.Sin(t*0.13+seed*5.1)) / 3
}

func r1(v float64) float64 { return math.Round(v*10) / 10 }

// Forecast answers like /v1/forecast.
func Forecast(lat, lon float64, now time.Time) map[string]any {
	p := near(lat, lon)
	loc, _ := time.LoadLocation(p.Zone)
	local := now.In(loc)
	start := time.Date(local.Year(), local.Month(), local.Day()-1, 0, 0, 0, 0, loc)
	hourly, daily := map[string][]any{}, map[string][]any{}
	var current map[string]any
	for d := 0; d < 11; d++ {
		midnight := start.AddDate(0, 0, d)
		day := dayOf(p, midnight, hourly)
		for k, v := range day {
			daily[k] = append(daily[k], v)
		}
	}
	for i, t := range hourly["time"] {
		at := t.(int64)
		if at <= now.Unix() && now.Unix() < at+3600 {
			current = map[string]any{"time": now.Unix() / 900 * 900, "interval": 900}
			for k, v := range hourly {
				if k != "time" {
					current[k] = v[i]
				}
			}
			current["precipitation"] = r1(hourly["precipitation"][i].(float64) / 4)
		}
	}
	quarters := map[string][]any{}
	for i := 0; i < 8; i++ {
		t := now.Unix()/900*900 + int64(i)*900
		v := 0.0
		for j, h := range hourly["time"] {
			if at := h.(int64); at <= t && t < at+3600 {
				v = hourly["precipitation"][j].(float64) / 4
			}
		}
		quarters["time"] = append(quarters["time"], t)
		quarters["precipitation"] = append(quarters["precipitation"], math.Round(v*100)/100)
	}
	_, offset := local.Zone()
	return map[string]any{"latitude": lat, "longitude": lon, "timezone": p.Zone, "utc_offset_seconds": offset,
		"current": current, "hourly": hourly, "daily": daily, "minutely_15": quarters}
}

// dayOf adds the hours of a day and returns its summary.
func dayOf(p Place, midnight time.Time, hourly map[string][]any) map[string]any {
	seed := p.Lat + p.Lon
	n := float64(midnight.Unix() / 86400)
	mean := p.Mean + 4*wave(n, seed)
	wetness := p.Wet + 0.5*wave(n*1.7, seed+1)
	lo, hi, sum, snowSum, probMax, windMax, gustMax, uvMax, code := 99.0, -99.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0
	const rise, set = 6, 20
	for h := 0; h < 24; h++ {
		t := midnight.Add(time.Duration(h) * time.Hour)
		x := n*24 + float64(h)
		temp := r1(mean + 5*math.Sin(float64(h-9)/24*2*math.Pi) + 0.6*wave(x, seed))
		cloud := math.Max(0, math.Min(100, 50+wetness*45+45*wave(x*0.5, seed+3)))
		chance := math.Round(math.Max(0, math.Min(97, 100*(wetness-0.25)+70*wave(x*0.6, seed+7))))
		rain := 0.0
		if chance > 45 {
			rain = r1((chance - 40) / 18 * (1 + 0.5*wave(x, seed)))
		}
		c := codeOf(cloud, rain, temp, chance)
		snow := 0.0
		if c >= 71 && c <= 75 {
			snow = r1(rain * 0.7)
		}
		light := math.Max(0, math.Sin(float64(h-rise)/(set-rise)*math.Pi))
		uv := r1(light * (9 - math.Abs(p.Lat)/9) * (1 - cloud/160))
		wind := r1(14 + 10*wave(x*0.4, seed+9))
		gust := r1(wind*1.7 + 3)
		isDay := 0
		if h >= rise && h < set {
			isDay = 1
		}
		values := map[string]any{"time": t.Unix(), "temperature_2m": temp, "apparent_temperature": r1(temp - wind/12 + 0.5),
			"relative_humidity_2m": math.Round(62 + 20*wave(x*0.5, seed+2) + rain*3), "dew_point_2m": r1(temp - 7),
			"precipitation_probability": chance, "precipitation": rain, "snowfall": snow, "weather_code": c,
			"cloud_cover": math.Round(cloud), "pressure_msl": r1(1014 + 9*wave(x*0.2, seed+4)),
			"visibility": math.Round(24000 - rain*4000), "wind_speed_10m": wind,
			"wind_direction_10m": math.Mod(math.Round(200+80*wave(x*0.3, seed)), 360), "wind_gusts_10m": gust, "uv_index": uv, "is_day": isDay}
		for k, v := range values {
			hourly[k] = append(hourly[k], v)
		}
		lo, hi, sum, snowSum = math.Min(lo, temp), math.Max(hi, temp), sum+rain, snowSum+snow
		probMax, windMax, gustMax, uvMax = math.Max(probMax, chance), math.Max(windMax, wind), math.Max(gustMax, gust), math.Max(uvMax, uv)
		if h >= 7 && h <= 21 {
			code = max(code, c)
		}
	}
	return map[string]any{"time": midnight.Unix(), "weather_code": code, "temperature_2m_max": hi, "temperature_2m_min": lo,
		"precipitation_sum": r1(sum), "snowfall_sum": r1(snowSum), "precipitation_probability_max": probMax,
		"wind_speed_10m_max": windMax, "wind_gusts_10m_max": gustMax, "uv_index_max": uvMax,
		"sunrise": midnight.Add(rise*time.Hour + 12*time.Minute).Unix(), "sunset": midnight.Add(set*time.Hour - 8*time.Minute).Unix()}
}

func codeOf(cloud, rain, temp, chance float64) int {
	switch {
	case rain > 0 && temp < 1.5:
		return map[bool]int{true: 73, false: 71}[rain > 1]
	case rain > 3.5:
		return 95
	case rain > 1.5:
		return 63
	case rain > 0.4:
		return 61
	case rain > 0:
		return 51
	case cloud > 85:
		return 3
	case cloud > 45:
		return 2
	case cloud > 20:
		return 1
	}
	return 0
}

// European and US index of each pollutant, by the tops of their bands.
var bands = map[string][2][]float64{
	"pm2_5":            {{5, 15, 50, 90, 140}, {9, 35.4, 55.4, 125.4, 225.4}},
	"pm10":             {{15, 45, 120, 195, 270}, {54, 154, 254, 354, 424}},
	"nitrogen_dioxide": {{10, 25, 60, 100, 150}, {100, 188, 677, 1220, 2348}},
	"ozone":            {{60, 100, 120, 160, 180}, {106, 137, 167, 206, 392}},
	"sulphur_dioxide":  {{20, 40, 125, 190, 275}, {92, 196, 485, 796, 1582}},
}
var usTops = []float64{50, 100, 150, 200, 300}

func index(v float64, tops []float64, points []float64) float64 {
	from, base := 0.0, 0.0
	for i, top := range tops {
		if v <= top {
			return math.Round(base + (v-from)/(top-from)*(points[i]-base))
		}
		from, base = top, points[i]
	}
	last := len(tops) - 1
	return math.Round(points[last] * v / tops[last])
}

// Air answers like /v1/air-quality.
func Air(lat, lon float64, now time.Time) map[string]any {
	p := near(lat, lon)
	loc, _ := time.LoadLocation(p.Zone)
	local := now.In(loc)
	start := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	europe := strings.HasPrefix(p.Zone, "Europe/")
	hourly := map[string][]any{}
	put := func(k string, v any) { hourly[k] = append(hourly[k], v) }
	for i := 0; i < 5*24; i++ {
		t := start.Add(time.Duration(i) * time.Hour)
		h := float64(i % 24)
		x := float64(t.Unix() / 3600)
		rush := math.Exp(-math.Pow(h-8, 2)/5) + math.Exp(-math.Pow(h-19, 2)/7)
		sun := math.Max(0, math.Sin((h-7)/14*math.Pi))
		seed := p.Lat - p.Lon
		values := map[string]float64{
			"pm2_5":            r1(p.Dust * (5 + 6*rush + 3*wave(x*0.3, seed)) * 0.9),
			"pm10":             r1(p.Dust * (10 + 9*rush + 5*wave(x*0.3, seed+1))),
			"nitrogen_dioxide": r1(math.Min(170, p.Dust*(7+19*rush+3*wave(x*0.4, seed+2)))),
			"ozone":            r1(48 + 44*sun + 10*wave(x*0.2, seed+3)),
			"sulphur_dioxide":  r1(p.Dust * (2 + wave(x*0.2, seed+4))),
		}
		eu, us := 0.0, 0.0
		for k, v := range values {
			b := bands[k]
			e, u := index(v, b[0], []float64{20, 40, 60, 80, 100}), index(v, b[1], usTops)
			put(k, v)
			put("european_aqi_"+k, e)
			put("us_aqi_"+k, u)
			eu, us = math.Max(eu, e), math.Max(us, u)
		}
		put("time", t.Unix())
		put("european_aqi", eu)
		put("us_aqi", us)
		for k, top := range map[string]float64{"alder_pollen": 0, "birch_pollen": 90, "grass_pollen": 34, "mugwort_pollen": 0, "olive_pollen": 6, "ragweed_pollen": 0} {
			if !europe {
				put(k, nil)
				continue
			}
			put(k, r1(top*(0.4+sun)*(1+0.3*wave(x*0.2, seed))))
		}
	}
	return map[string]any{"latitude": lat, "longitude": lon, "timezone": p.Zone, "hourly": hourly}
}

// Warning is a CAP message for the area around a point.
func Warning(lat, lon float64, now time.Time) string {
	stamp := func(h int) string {
		return now.Truncate(time.Hour).Add(time.Duration(h) * time.Hour).Format("2006-01-02T15:04:05-07:00")
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<alert xmlns="urn:oasis:names:tc:emergency:cap:1.2"><identifier>fake-1</identifier><status>Actual</status><msgType>Alert</msgType>
<info><language>en-GB</language><category>Met</category><event>Thunderstorm</event><urgency>Future</urgency><severity>Moderate</severity><certainty>Likely</certainty>
<onset>%s</onset><expires>%s</expires><senderName>National weather service (sample data)</senderName>
<headline>Yellow thunderstorm warning</headline><description>Thunderstorms with heavy rain and gusts up to 70 km/h are likely.</description>
<instruction>Stay away from tall trees and open water. Secure loose things outside.</instruction>
<area><areaDesc>The whole region</areaDesc><polygon>%.2f,%.2f %.2f,%.2f %.2f,%.2f %.2f,%.2f %.2f,%.2f</polygon></area></info></alert>`,
		stamp(2), stamp(8), lat-1, lon-1, lat-1, lon+1, lat+1, lon+1, lat+1, lon-1, lat-1, lon-1)
}

func answer(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func asked(r *http.Request, name string) float64 {
	v, _ := strconv.ParseFloat(r.URL.Query().Get(name), 64)
	return v
}

// Handler serves all the services at one address. now is asked at each
// request, so a test can stop the time.
func Handler(now func() time.Time) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/forecast", func(w http.ResponseWriter, r *http.Request) {
		answer(w, ofModel(Forecast(asked(r, "latitude"), asked(r, "longitude"), now()), r.URL.Query().Get("models")))
	})
	mux.HandleFunc("GET /v1/air-quality", func(w http.ResponseWriter, r *http.Request) {
		answer(w, ofModel(Air(asked(r, "latitude"), asked(r, "longitude"), now()), r.URL.Query().Get("domains")))
	})
	mux.HandleFunc("GET /v1/search", func(w http.ResponseWriter, r *http.Request) {
		results := []map[string]any{}
		for _, p := range Places {
			if strings.HasPrefix(strings.ToLower(p.Name), strings.ToLower(r.URL.Query().Get("name"))) {
				results = append(results, map[string]any{"name": p.Name, "admin1": p.Region, "country": p.Country, "latitude": p.Lat, "longitude": p.Lon})
			}
		}
		answer(w, map[string]any{"results": results})
	})
	// OpenStreetMap: it knows one street and one district.
	mux.HandleFunc("GET /search", func(w http.ResponseWriter, r *http.Request) {
		results := []map[string]any{}
		for _, p := range Streets {
			if strings.Contains(strings.ToLower(p["display_name"].(string)), strings.ToLower(r.URL.Query().Get("q"))) {
				results = append(results, p)
			}
		}
		answer(w, results)
	})
	stations(mux, now)
	mux.HandleFunc("GET /tile/{z}/{x}/{y}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(ground)
	})
	alerts(mux, now)
	return mux
}

// alerts is the server with the official warnings.
func alerts(mux *http.ServeMux, now func() time.Time) {
	mux.HandleFunc("GET /alert/area", func(w http.ResponseWriter, r *http.Request) {
		// Only the first place is warned: most of the time there is no
		// warning, and that has to look right too.
		if near(asked(r, "min_lat"), asked(r, "min_lon")).Name == Places[0].Name {
			answer(w, []string{"fake-1"})
			return
		}
		answer(w, []string{})
	})
	mux.HandleFunc("GET /alert/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, Warning(Places[0].Lat, Places[0].Lon, now()))
	})
}
