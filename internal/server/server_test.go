package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.buetow.org/outside/internal/fake"
	"git.buetow.org/outside/internal/places"
	"git.buetow.org/outside/internal/remote"
	"git.buetow.org/outside/internal/weather"
)

const password = "a-long-password"

type world struct {
	t     *testing.T
	now   time.Time
	srv   *httptest.Server
	asked int
	down  bool
}

func start(t *testing.T) *world {
	w := &world{t: t, now: time.Date(2026, 5, 14, 8, 20, 0, 0, time.UTC)}
	clock := func() time.Time { return w.now }
	services := fake.Handler(clock)
	up := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if w.down {
			rw.WriteHeader(503)
			return
		}
		if r.URL.Path == "/v1/forecast" {
			w.asked++
		}
		services.ServeHTTP(rw, r)
	}))
	t.Cleanup(up.Close)
	s, err := New(Config{Password: password, Data: t.TempDir(), Now: clock, Services: weather.Services{Forecast: up.URL, Air: up.URL, Search: up.URL, Address: up.URL, Alerts: up.URL, Sensors: up.URL, Official: up.URL, Token: "token"}, Tiles: up.URL + "/tile/{z}/{x}/{y}.png"})
	if err != nil {
		t.Fatal(err)
	}
	w.srv = httptest.NewServer(s.Handler())
	t.Cleanup(w.srv.Close)
	return w
}

func (w *world) get(path, pass string) (int, string) {
	w.t.Helper()
	req, _ := http.NewRequest("GET", w.srv.URL+path, nil)
	req.Header.Set(remote.Header, pass)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		w.t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(body)
}

func TestPasswordIsNeeded(t *testing.T) {
	w := start(t)
	for _, path := range []string{"/api/info", "/api/report?lat=1&lon=1", "/api/search?q=Sofia", "/api/addresses?q=Lozenets", "/api/stations?box=1,1,2,2", "/api/station?id=sensors:1", "/api/tile/1/1/1"} {
		if code, _ := w.get(path, ""); code != 401 {
			t.Errorf("%s: %d", path, code)
		}
	}
	if code, _ := w.get("/", ""); code != 200 {
		t.Errorf("the page: %d", code)
	}
	if code, body := w.get("/api/info", password); code != 200 || !strings.Contains(body, "outside") {
		t.Errorf("%d %s", code, body)
	}
	if _, err := New(Config{Password: "short", Data: t.TempDir()}); err == nil {
		t.Error("a short password was taken")
	}
}

func TestGuessing(t *testing.T) {
	w := start(t)
	for range guesses {
		if code, _ := w.get("/api/info", "wrong"); code != 401 {
			t.Fatal(code)
		}
	}
	if code, _ := w.get("/api/info", password); code != 429 {
		t.Errorf("after ten guesses: %d", code)
	}
	w.now = w.now.Add(7 * time.Second)
	if code, _ := w.get("/api/info", password); code != 200 {
		t.Errorf("after a pause: %d", code)
	}
}

func TestReport(t *testing.T) {
	w := start(t)
	path := "/api/report?lat=42.7&lon=23.32&units=us"
	code, body := w.get(path, password)
	var r weather.Report
	if err := json.Unmarshal([]byte(body), &r); err != nil || code != 200 || r.Units.Temp != "°F" || r.Air == nil || len(r.Alerts) != 1 {
		t.Fatalf("%d %v", code, err)
	}
	w.get(path, password)
	if w.asked != 1 {
		t.Errorf("asked %d times", w.asked)
	}
	w.now = w.now.Add(time.Hour)
	w.down = true
	if code, _ := w.get(path, password); code != 200 {
		t.Errorf("without the service, with an old forecast: %d", code)
	}
	if code, _ := w.get("/api/report?lat=10&lon=10", password); code != 502 {
		t.Errorf("without any: %d", code)
	}
	if code, _ := w.get("/api/report?lat=100&lon=10", password); code != 400 {
		t.Errorf("nowhere: %d", code)
	}
}

func TestSync(t *testing.T) {
	w := start(t)
	c, err := remote.New(w.srv.URL, password)
	if err != nil {
		t.Fatal(err)
	}
	phone, laptop := &places.List{}, &places.List{}
	phone.Add(places.New("Sofia", "", "Bulgaria", 42.7, 23.32), w.now)
	laptop.Add(places.New("London", "", "UK", 51.51, -0.13), w.now)
	for _, l := range []*places.List{phone, laptop, phone} {
		sent := append([]places.Place{}, l.All...)
		answer, err := c.Sync(context.Background(), sent)
		if err != nil {
			t.Fatal(err)
		}
		l.Adopt(answer, sent)
	}
	if len(phone.Shown()) != 2 || len(laptop.Shown()) != 2 {
		t.Errorf("%+v %+v", phone, laptop)
	}
	c.Password = "wrong"
	if _, err := c.Sync(context.Background(), nil); err != remote.ErrPassword {
		t.Error(err)
	}
	c.Password = password
	if _, err := c.Sync(context.Background(), []places.Place{{ID: "x"}}); err == nil {
		t.Error("an unusable place was taken")
	}
}

func TestAddresses(t *testing.T) {
	w := start(t)
	code, body := w.get("/api/addresses?q=vitosha", password)
	if code != 200 || !strings.Contains(body, `"Vitosha Boulevard 15"`) || !strings.Contains(body, `"lat":42.7,`) {
		t.Errorf("%d %s", code, body)
	}
	if code, _ := w.get("/api/addresses?q="+strings.Repeat("x", 201), password); code != 400 {
		t.Errorf("too long: %d", code)
	}
}

func TestSources(t *testing.T) {
	w := start(t)
	for query, want := range map[string]string{
		"":                             `"measured":false`,
		"&air=sensors":                 "the middle of 5 devices",
		"&air=sensors&pick=nearest":    "away by Sensor 101",
		"&station=official:1":          "by Park, Sofia",
		"&model=ecmwf":                 `"model":"ECMWF"`,
		"&model=../../etc&station=x:y": `"model":""`,
	} {
		if code, body := w.get("/api/report?lat=42.7&lon=23.32"+query, password); code != 200 || !strings.Contains(body, want) {
			t.Errorf("%s: %d, no %s", query, code, want)
		}
	}
	if code, body := w.get("/api/stations?network=sensors&box=42.6,23.2,42.8,23.4", password); code != 200 || strings.Count(body, `"id"`) != 8 || !strings.Contains(body, `"band":"`) {
		t.Errorf("%d %s", code, body)
	}
	for _, box := range []string{"", "42.6,23.2,42.8", "1,2,60,70"} {
		if code, _ := w.get("/api/stations?network=sensors&box="+box, password); code == 200 {
			t.Errorf("box %q was answered", box)
		}
	}
	if code, body := w.get("/api/station?id=official:1", password); code != 200 || !strings.Contains(body, `"nitrogen_dioxide"`) {
		t.Errorf("%d %s", code, body)
	}
	if code, _ := w.get("/shared/sources.json", ""); code != 200 {
		t.Error("the page cannot show what there is to choose")
	}
}

func TestTiles(t *testing.T) {
	w := start(t)
	if code, body := w.get("/api/tile/12/2313/1510", password); code != 200 || !strings.HasPrefix(body, "\x89PNG") {
		t.Errorf("%d", code)
	}
	for _, path := range []string{"0/1/0", "20/1/1", "-1/0/0", "a/b/c", "3/1/9"} {
		if code, _ := w.get("/api/tile/"+path, password); code == 200 {
			t.Errorf("%s is no part of the map", path)
		}
	}
}
