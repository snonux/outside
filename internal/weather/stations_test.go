package weather

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"git.buetow.org/outside/internal/fake"
	"time"
)

func TestStationAnswers(t *testing.T) {
	data, err := os.ReadFile("../../testdata/stations.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Sensors     json.RawMessage
		WantSensors []Station `json:"want_sensors"`
		Bounds      []json.RawMessage
		WantBounds  []Station `json:"want_bounds"`
		Feed        json.RawMessage
		WantFeed    Station `json:"want_feed"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	if got, err := parseSensors(f.Sensors); err != nil || !reflect.DeepEqual(got, f.WantSensors) {
		t.Errorf("%v\n got %+v\nwant %+v", err, got, f.WantSensors)
	}
	if got := parseOfficial(f.Bounds); !reflect.DeepEqual(got, f.WantBounds) {
		t.Errorf("\n got %+v\nwant %+v", got, f.WantBounds)
	}
	if got, err := parseFeed(f.Feed); err != nil || !reflect.DeepEqual(got, f.WantFeed) {
		t.Errorf("%v\n got %+v\nwant %+v", err, got, f.WantFeed)
	}
}

// fetched is a report of the made-up Sofia from the sources given.
func fetched(t *testing.T, services Services, src Sources) *Report {
	t.Helper()
	now := at("2026-05-14T08:20:00Z")
	raw, err := NewClient(services).Fetch(context.Background(), 42.7, 23.32, now, src)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Build(raw, now, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSources(t *testing.T) {
	srv := httptest.NewServer(fake.Handler(func() time.Time { return at("2026-05-14T08:20:00Z") }))
	defer srv.Close()
	auto := fetched(t, all(srv.URL), Sources{Air: "auto", Model: "nonsense"})
	if auto.Air.Measured || auto.Model != "" {
		t.Errorf("%+v", auto.Air)
	}
	model := fetched(t, all(srv.URL), Sources{Model: "ecmwf", Air: "global"})
	if model.Model != "ECMWF" || model.Hours[12].Temp != auto.Hours[12].Temp-2 {
		t.Errorf("%s %v %v", model.Model, model.Hours[12].Temp, auto.Hours[12].Temp)
	}
	if model.Hours[12].UV == 0 || len(model.Pollen) == 0 {
		t.Error("a gap of the model looks like a zero")
	}
	if model.Air.Index == auto.Air.Index {
		t.Error("the air is not that of the model")
	}
	sensors := fetched(t, all(srv.URL), Sources{Air: "sensors"})
	if a := sensors.Air; !a.Measured || a.Calculated == nil || *a.Calculated != auto.Air.Index || !strings.Contains(a.Source, "middle of 5 devices") {
		t.Errorf("%+v", a)
	}
	one := fetched(t, all(srv.URL), Sources{Station: "official:1"})
	if !strings.Contains(one.Air.Source, "by Park, Sofia (World Air Quality Index)") {
		t.Error(one.Air.Source)
	}
	services := all(srv.URL)
	services.Token = ""
	if r := fetched(t, services, Sources{Air: "official"}); !strings.Contains(r.Air.Source, "need a token") {
		t.Error(r.Air.Source)
	}
	services.Token = "wrong"
	if r := fetched(t, services, Sources{Air: "official"}); !strings.Contains(r.Air.Source, "Invalid key") {
		t.Error(r.Air.Source)
	}
}

func TestMapOfStations(t *testing.T) {
	asked := ""
	h := fake.Handler(func() time.Time { return at("2026-05-14T08:20:00Z") })
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.String()
		h.ServeHTTP(w, r)
	}))
	defer srv.Close()
	c := NewClient(all(srv.URL))
	box, ok := ParseBox("42.6512, 23.2512, 42.7512, 23.3512")
	got, err := c.Stations(context.Background(), "sensors", box)
	if !ok || err != nil || len(got) != 8 {
		t.Errorf("%v %+v", err, got)
	}
	if !strings.Contains(asked, "box=42.65,23.25,42.76,23.36&type=") {
		t.Errorf("asked too precisely: %s", asked)
	}
	if got, err := c.Stations(context.Background(), "official", box); err != nil || len(got) != 2 || *got[0].US != 40 {
		t.Errorf("%v %+v", err, got)
	}
	for _, bad := range []string{"1,2,3", "3,2,1,4", "a,b,c,d", "95,2,96,3"} {
		if _, ok := ParseBox(bad); ok {
			t.Error(bad)
		}
	}
	if _, err := c.Stations(context.Background(), "sensors", Box{40, 20, 45, 25}); err == nil {
		t.Error("half a continent was asked for")
	}
	r := ReadingOf(got[0], Options{})
	if r.Index == nil || r.Scale != "eu" || r.Band == "" {
		t.Errorf("%+v", r)
	}
}
