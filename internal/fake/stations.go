package fake

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ofModel makes an answer that of one weather or air model: a bit
// different from the automatic choice, and without what models lack.
func ofModel(v any, model string) any {
	if model == "" {
		return v
	}
	data, _ := json.Marshal(v)
	var m map[string]any
	_ = json.Unmarshal(data, &m)
	hourly, _ := m["hourly"].(map[string]any)
	for name, values := range hourly {
		list, _ := values.([]any)
		for i := range list {
			n, ok := list[i].(float64)
			switch {
			case name == "uv_index" || strings.HasSuffix(name, "_pollen"):
				list[i] = nil
			case ok && name == "temperature_2m":
				list[i] = math.Round((n-2)*10) / 10
			case ok && strings.Contains(name, "aqi"):
				list[i] = math.Round(n / 2)
			}
		}
	}
	return m
}

// ground is a piece of a map where nothing is but a grid.
var ground = func() []byte {
	img := image.NewPaletted(image.Rect(0, 0, 256, 256), color.Palette{color.RGBA{236, 238, 232, 255}, color.RGBA{212, 216, 206, 255}})
	for i := range 256 {
		for _, line := range []int{0, 64, 128, 192} {
			img.SetColorIndex(i, line, 1)
			img.SetColorIndex(line, i, 1)
		}
	}
	b := &bytes.Buffer{}
	_ = png.Encode(b, img)
	return b.Bytes()
}()

// device is one made-up sensor: where it is from the middle of a town,
// and how its dust compares with what the model says.
type device struct {
	id          int
	north, east float64
	factor      float64
	indoor      int
}

var devices = []device{
	{101, 0.004, 0.003, 0.7, 0}, {102, -0.006, 0.008, 1.5, 0}, {103, 0.009, -0.010, 1.1, 0}, {104, -0.011, -0.006, 0.9, 0},
	{105, 0.013, 0.012, 1.3, 0}, {106, 0.002, -0.004, 5, 1}, {107, -0.021, 0.027, 2.2, 0}, {108, 0.031, -0.024, 0.5, 0},
	{109, 0.001, 0.001, 0, 0}, // broken: it says 999.9
	{110, -0.034, -0.038, 3.1, 0},
}

// stations answers as Sensor.Community and as the World Air Quality
// Index do.
func stations(mux *http.ServeMux, now func() time.Time) {
	answer := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("GET /airrohr/v1/filter/{what}", func(w http.ResponseWriter, r *http.Request) {
		// area=lat,lon,km&type=... or box=lat,lon,lat,lon&type=...: here
		// it is part of the path.
		what, _, _ := strings.Cut(r.PathValue("what"), "&")
		kind, list, _ := strings.Cut(what, "=")
		n := numbers(list)
		out := []any{}
		for _, p := range Places {
			for _, d := range devices {
				lat, lon := p.Lat+d.north, p.Lon+d.east
				if (kind == "area" && len(n) == 3 && math.Hypot(lat-n[0], lon-n[1])*111 <= n[2]) ||
					(kind == "box" && len(n) == 4 && n[0] <= lat && lat <= n[2] && n[1] <= lon && lon <= n[3]) {
					out = append(out, record(p, d, now()))
				}
			}
		}
		answer(w, out)
	})
	mux.HandleFunc("GET /airrohr/v1/sensor/{id}/", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		out := []any{}
		for i, p := range Places {
			for _, d := range devices {
				if i*1000+d.id == id {
					out = append(out, record(p, d, now()))
				}
			}
		}
		answer(w, out)
	})
	official(mux, answer, now)
}

func numbers(s string) []float64 {
	out := []float64{}
	for _, p := range strings.Split(s, ",") {
		v, _ := strconv.ParseFloat(p, 64)
		out = append(out, v)
	}
	return out
}

func number(p Place) int {
	for i, q := range Places {
		if q.Name == p.Name {
			return i
		}
	}
	return 0
}

func record(p Place, d device, now time.Time) any {
	fine := fmt.Sprintf("%.2f", 9*p.Dust*d.factor)
	coarse := fmt.Sprintf("%.2f", 15*p.Dust*d.factor)
	if d.factor == 0 {
		fine, coarse = "999.90", "1999.90"
	}
	return map[string]any{
		"timestamp": now.UTC().Add(-time.Minute).Format(time.DateTime),
		"sensor":    map[string]any{"id": number(p)*1000 + d.id, "sensor_type": map[string]any{"name": "SDS011"}},
		"location":  map[string]any{"latitude": fmt.Sprintf("%.4f", p.Lat+d.north), "longitude": fmt.Sprintf("%.4f", p.Lon+d.east), "indoor": d.indoor},
		"sensordatavalues": []any{
			map[string]any{"value_type": "P1", "value": coarse}, map[string]any{"value_type": "P2", "value": fine},
		},
	}
}

// official has two stations a town, and wants a token.
func official(mux *http.ServeMux, answer func(http.ResponseWriter, any), now func() time.Time) {
	refused := func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Query().Get("token") != "" && r.URL.Query().Get("token") != "wrong" {
			return false
		}
		answer(w, map[string]any{"status": "error", "data": "Invalid key"})
		return true
	}
	names := []string{"Park", "Main road"}
	mux.HandleFunc("GET /v2/map/bounds", func(w http.ResponseWriter, r *http.Request) {
		if refused(w, r) {
			return
		}
		n := numbers(r.URL.Query().Get("latlng"))
		out := []any{}
		for i, p := range Places {
			for j, name := range names {
				if lat, lon := p.Lat+0.01*float64(1-2*j), p.Lon+0.02; len(n) == 4 && n[0] <= lat && lat <= n[2] && n[1] <= lon && lon <= n[3] {
					out = append(out, map[string]any{"uid": i*10 + j + 1, "lat": lat, "lon": lon, "aqi": strconv.Itoa(40 + 45*j),
						"station": map[string]any{"name": name + ", " + p.Name, "time": now().UTC().Add(-time.Hour).Format(time.RFC3339)}})
				}
			}
		}
		answer(w, map[string]any{"status": "ok", "data": out})
	})
	mux.HandleFunc("GET /feed/{id}/", func(w http.ResponseWriter, r *http.Request) {
		if refused(w, r) {
			return
		}
		id, _ := strconv.Atoi(strings.TrimPrefix(r.PathValue("id"), "@"))
		i, j := (id-1)/10, (id-1)%10
		if id < 1 || i >= len(Places) || j >= len(names) {
			answer(w, map[string]any{"status": "error", "data": "Unknown station"})
			return
		}
		p, k := Places[i], float64(j)
		v := func(n float64) map[string]float64 { return map[string]float64{"v": n} }
		answer(w, map[string]any{"status": "ok", "data": map[string]any{
			"idx": id, "city": map[string]any{"name": names[j] + ", " + p.Name, "geo": []float64{p.Lat + 0.01*(1-2*k), p.Lon + 0.02}},
			"time": map[string]any{"iso": now().UTC().Add(-time.Hour).Format(time.RFC3339)},
			"iaqi": map[string]any{"pm25": v(40 + 45*k), "pm10": v(18 + 20*k), "no2": v(9 + 22*k), "o3": v(24 - 12*k), "t": v(18)},
		}})
	})
}
