package weather

import (
	"cmp"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"git.buetow.org/outside/internal/fake"
)

var update = flag.Bool("update", false, "write testdata/golden.json and measured.json anew")

// golden is one row of testdata/golden.json: what a report says about
// a file at a moment. The Dart tests check the same rows, which is what
// keeps the app and the terminal from telling different stories.
type golden struct {
	File      string  `json:"file"`
	Now       int64   `json:"now"`
	Units     string  `json:"units"`
	Index     string  `json:"index"`
	Sensitive bool    `json:"sensitive"`
	Report    *Report `json:"report"`
}

func load(t *testing.T, file string) *Raw {
	t.Helper()
	data, err := os.ReadFile("../../testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	raw := &Raw{}
	if err := json.Unmarshal(data, raw); err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestGolden(t *testing.T) {
	files, _ := filepath.Glob("../../testdata/raw_*.json")
	if len(files) < 7 {
		t.Fatal("test data is missing")
	}
	rows := []golden{}
	units := []string{"metric", "us", "uk", "metric-ms"}
	n := 0
	for _, f := range files {
		file := filepath.Base(f)
		raw := load(t, file)
		// The fetch, the same evening, and next day from what was kept.
		for _, later := range []int64{0, 12 * 3600, 31 * 3600} {
			g := golden{File: file, Now: raw.Fetched + later, Units: units[n%4], Index: "auto", Sensitive: n%3 == 0}
			n++
			r, err := Build(raw, time.Unix(g.Now, 0), Options{Units: g.Units, Index: g.Index, Sensitive: g.Sensitive})
			if err != nil {
				t.Fatal(file, err)
			}
			full := len(r.Hours)
			if full < 190 {
				t.Errorf("%s: only %d hours", file, full)
			}
			r.Hours = r.Hours[:30] // enough to compare, and a file one can read
			g.Report = r
			rows = append(rows, g)
		}
	}
	checkFile(t, "../../testdata/golden.json", rows)
}

// checkFile compares with a file that the Dart tests read as well.
func checkFile(t *testing.T, path string, rows any) {
	t.Helper()
	got, _ := json.MarshalIndent(rows, "", " ")
	got = append(got, '\n')
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if want, _ := os.ReadFile(path); string(want) != string(got) {
		t.Errorf("reports differ from %s; if that is meant: go test ./internal/weather -update", path)
	}
}

// measuredRow is one row of testdata/measured.json: the air with devices
// nearby. The rest of such a report is as in golden.json.
type measuredRow struct {
	Now          int64     `json:"now"`
	Units        string    `json:"units"`
	Pick         string    `json:"pick,omitempty"`
	Sources      Sources   `json:"sources"`
	Stations     []Station `json:"stations,omitempty"`
	StationsFail string    `json:"stations_fail,omitempty"`

	Model string   `json:"model"`
	Air   *Air     `json:"air"`
	Hour  *float64 `json:"hour"` // the index of the current hour
	Next  *float64 `json:"next"` // and of the next, which nobody can measure
	Day   *float64 `json:"day"`
}

// measuredRows are about the number of devices, their silence, the
// chosen one, and what a report says of each.
func measuredRows(at int64) []measuredRow {
	device := func(id string, km, fine, coarse float64) Station {
		return Station{ID: id, Name: "Sensor " + id[8:], Lat: 42.7, Lon: 23.32, Km: km, Time: at - 120, Values: map[string]float64{"pm2_5": fine, "pm10": coarse}}
	}
	three := []Station{device("sensors:1", 0.4, 61, 80), device("sensors:2", 0.9, 22, 31), device("sensors:3", 1.6, 17.5, 24)}
	official := Station{ID: "official:7", Name: "Hipodruma", Km: 1.9, Time: at - 1800, Values: map[string]float64{"pm2_5": 3, "pm10": 9, "nitrogen_dioxide": 71, "ozone": 12, "sulphur_dioxide": 4}}
	return []measuredRow{
		{Sources: Sources{Air: "sensors"}, Stations: three},
		{Sources: Sources{Air: "sensors"}, Stations: three, Pick: "nearest", Units: "us"},
		{Sources: Sources{Air: "sensors"}, Stations: three[:2], Units: "uk"},
		{Sources: Sources{Air: "sensors"}, Stations: three, Now: at + 6*3600}, // silent since
		{Sources: Sources{Air: "sensors"}},
		{Sources: Sources{Air: "sensors", Station: "sensors:9"}, Stations: three},
		{Sources: Sources{Station: "official:7", Model: "ecmwf"}, Stations: []Station{official}},
		{Sources: Sources{Station: "official:7"}},
		{Sources: Sources{Air: "official"}, StationsFail: "the official stations need a token, see the settings"},
		{Sources: Sources{Air: "global"}},
		{Sources: Sources{Air: "europe"}},
	}
}

func TestMeasured(t *testing.T) {
	raw := load(t, "raw_sofia.json")
	rows := measuredRows(raw.Fetched)
	for i := range rows {
		m := &rows[i]
		m.Units, m.Now = cmp.Or(m.Units, "metric"), cmp.Or(m.Now, raw.Fetched)
		raw.Sources, raw.Stations, raw.StationsFail = m.Sources, m.Stations, m.StationsFail
		r, err := Build(raw, time.Unix(m.Now, 0), Options{Units: m.Units, Pick: m.Pick})
		if err != nil {
			t.Fatal(err)
		}
		m.Model, m.Air, m.Hour, m.Next, m.Day = r.Model, r.Air, r.Hours[r.NowIndex].Air, r.Hours[r.NowIndex+1].Air, r.Days[0].Air
	}
	checkFile(t, "../../testdata/measured.json", rows)
}

// Without the model's air the devices alone make a report.
func TestMeasuredAlone(t *testing.T) {
	raw := load(t, "raw_delhi.json") // half an hour off
	raw.Air, raw.Sources, raw.Stations = nil, Sources{Air: "sensors"}, measuredRows(raw.Fetched)[0].Stations
	r, err := Build(raw, time.Unix(raw.Fetched, 0), Options{})
	if err != nil || r.Air == nil || r.Air.Index != 44 || r.Air.Calculated != nil || len(r.Air.Pollutants) != 2 || strings.Contains(r.Air.Source, "rest") {
		t.Errorf("%v %+v", err, r.Air)
	}
}

func TestExpired(t *testing.T) {
	raw := load(t, "raw_sofia.json")
	if _, err := Build(raw, time.Unix(raw.Fetched+20*86400, 0), Options{}); err != ErrExpired {
		t.Errorf("err = %v", err)
	}
}

// A change of the clocks must not move a day: Europe's falls on
// 25 October 2026.
func TestClocksChange(t *testing.T) {
	now := time.Date(2026, 10, 23, 10, 0, 0, 0, time.UTC)
	data, _ := json.Marshal(fake.Forecast(42.7, 23.32, now))
	r, err := Build(&Raw{Fetched: now.Unix(), Forecast: data}, now, Options{})
	if err != nil {
		t.Fatal(err)
	}
	for i, d := range r.Days {
		if want := now.AddDate(0, 0, i).Format("2006-01-02"); d.Date != want {
			t.Errorf("day %d is %s, want %s", i, d.Date, want)
		}
	}
	if r.Air != nil || r.AlertsOK {
		t.Error("without air data and warnings the report must say so")
	}
}

func hoursOf(f func(i int, h *Hour)) *builder {
	b := &builder{now: 1778745600, loc: time.UTC, scale: health.EU, r: &Report{Clock: 24}} // 08:00
	for i := 0; i < 48; i++ {
		h := Hour{Time: b.now + int64(i)*3600, Temp: 15, Feels: 15, Code: 2, Day: i < 12 || i > 21}
		f(i, &h)
		b.metric = append(b.metric, h)
	}
	b.r.Days = []Day{{Date: "2026-05-14"}, {Date: "2026-05-15"}}
	return b
}

func rainAt(from, to int, mm float64, code int) func(int, *Hour) {
	return func(i int, h *Hour) {
		if i >= from && i < to {
			h.Rain, h.Prob, h.Code = mm, 80, code
		}
	}
}

func TestHeadline(t *testing.T) {
	for _, c := range []struct {
		f    func(int, *Hour)
		want string
	}{
		{func(int, *Hour) {}, "Dry for the next 24 hours"},
		{rainAt(3, 5, 1, 61), "Light rain from 11:00 to 13:00, 80%"},
		{rainAt(0, 2, 3, 63), "Rain until 10:00"},
		{rainAt(0, 48, 9, 65), "Heavy rain for the next 24 hours"},
		{rainAt(20, 22, 0.5, 73), "Light snow tomorrow from 04:00 to 06:00, 80%"},
		{rainAt(4, 6, 2, 95), "Thunderstorms from 12:00 to 14:00, 80%"},
		{func(i int, h *Hour) {
			rainAt(8, 21, 2, 61)(i, h)
			if i == 9 {
				h.Code = 95
			}
		}, "Rain and thunderstorms from 16:00 to 05:00 tomorrow, 80%"},
		{rainAt(4, 6, 2, 66), "Freezing rain from 12:00 to 14:00, 80%"},
		{func(i int, h *Hour) { h.Rain, h.Prob = 0.4, 20 }, "Dry for the next 24 hours"},
	} {
		if got := hoursOf(c.f).headline(); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}

func TestBest(t *testing.T) {
	air := func(v float64) *float64 { return &v }
	for _, c := range []struct {
		name string
		f    func(int, *Hour)
		want string
	}{
		{"nothing in the way", func(int, *Hour) {}, "Any time today until dark"},
		{"rain in the morning", rainAt(0, 5, 2, 61), "13:00 to 20:00"},
		{"rain all day", rainAt(0, 12, 2, 61), "No dry daylight hours today"},
		{"bad air until noon", func(i int, h *Hour) {
			h.Air = air(30)
			if i < 4 {
				h.Air = air(70)
			}
		}, "12:00 to 20:00"},
		{"it is dark", func(i int, h *Hour) { h.Day = i > 21 }, "Any time tomorrow"},
	} {
		if got := hoursOf(c.f).best().Text; got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// The service gives the rain of an hour at its end.
func TestRainStandsAtTheEndOfItsHour(t *testing.T) {
	v := func(values ...float64) (out []*float64) {
		for _, x := range values {
			out = append(out, &x)
		}
		return out
	}
	h := series{"precipitation": v(0, 0, 2), "temperature_2m": v(10, 11, 12)}
	if got := during(h, "precipitation", 1); got != 2 {
		t.Errorf("rain of hour 1 is taken from %d, want 2", got)
	}
	if got := during(h, "precipitation", 2); got != 2 {
		t.Errorf("the last hour has only itself, got %d", got)
	}
	if got := during(h, "temperature_2m", 1); got != 1 {
		t.Errorf("the temperature is that of the moment, got %d", got)
	}
}

func TestSoon(t *testing.T) {
	q := func(values ...float64) series {
		s := series{}
		for i, v := range values {
			at := float64(1778745600 + (i+1)*900) // the end of the quarter
			s["time"] = append(s["time"], &at)
			s["precipitation"] = append(s["precipitation"], &v)
		}
		return s
	}
	for _, c := range []struct {
		q    series
		want string
	}{
		{q(0, 0, 0.3, 0.3), "Rain in about 30 minutes"},
		{q(0.4, 0.4, 0.4, 0), "Rain stops in about 45 minutes"},
		{q(0, 0, 0, 0), ""},
		{q(0.4, 0.4), ""},
		{q(), ""},
	} {
		b := hoursOf(func(_ int, h *Hour) { h.Prob = 80 })
		b.r.Current.Temp = 12
		b.f.Quarters = c.q
		if got := b.soon().Text; got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
	b := hoursOf(func(_ int, h *Hour) { h.Prob = 20 })
	b.f.Quarters = q(0, 0, 0.3, 0.3)
	if got := b.soon().Text; got != "" {
		t.Errorf("rain that is not likely: got %q, want nothing", got)
	}
}

func TestBandEdges(t *testing.T) {
	for v, want := range map[float64]string{0: "Good", 20: "Good", 21: "Fair", 60: "Moderate", 100: "Very poor", 180: "Extremely poor"} {
		if got := health.EU.band(v).Label; got != want {
			t.Errorf("EU %v: %s, want %s", v, got, want)
		}
	}
}

func TestCAP(t *testing.T) {
	data, _ := os.ReadFile("../../testdata/warning.xml")
	a, ok, err := ParseCAP(data, 42.7, 23.32)
	if err != nil || !ok || a.Severity != "moderate" || a.Title != "Yellow thunderstorm warning" || a.To-a.From != 6*3600 {
		t.Errorf("%+v %v %v", a, ok, err)
	}
	if _, ok, _ := ParseCAP(data, 48, 11); ok {
		t.Error("a warning for elsewhere was taken")
	}
	for _, change := range [][2]string{{"Alert</msgType>", "Cancel</msgType>"}, {">Actual<", ">Test<"}, {">Met<", ">Safety<"}, {">Future<", ">Past<"}} {
		if _, ok, _ := ParseCAP([]byte(strings.Replace(string(data), change[0], change[1], 1)), 42.7, 23.32); ok {
			t.Errorf("taken in spite of %s", change[1])
		}
	}
	if _, _, err := ParseCAP([]byte("<alert><info>"), 0, 0); err == nil {
		t.Error("a broken message is an error, not silence")
	}
}

func TestCurrentAlerts(t *testing.T) {
	got := currentAlerts([]Alert{{Title: "a", Severity: "minor"}, {Title: "over", Severity: "extreme", To: 10}, {Title: "b", Severity: "severe"}, {Title: "a", Severity: "minor"}}, 100)
	if len(got) != 2 || got[0].Title != "b" {
		t.Errorf("%+v", got)
	}
}
