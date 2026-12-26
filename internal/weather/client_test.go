package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.buetow.org/outside/internal/fake"
)

// all is one server that plays every service.
func all(url string) Services {
	return Services{Forecast: url, Air: url, Search: url, Address: url, Alerts: url, Sensors: url, Official: url, Token: "token"}
}

func at(t string) time.Time { v, _ := time.Parse(time.RFC3339, t); return v }

func TestFetch(t *testing.T) {
	now := at("2026-05-14T08:20:00Z")
	srv := httptest.NewServer(fake.Handler(func() time.Time { return now }))
	defer srv.Close()
	c := NewClient(all(srv.URL + "/"))
	raw, err := c.Fetch(context.Background(), 42.7, 23.32, now, Sources{})
	if err != nil || len(raw.Air) == 0 || !raw.AlertsOK || len(raw.Alerts) != 1 {
		t.Fatalf("%v %+v", err, raw)
	}
	r, err := Build(raw, now, Options{})
	if err != nil || r.Air == nil || len(r.Alerts) != 1 || len(r.Days) != 10 {
		t.Errorf("%v", err)
	}
}

// Only the forecast is needed.
func TestFetchParts(t *testing.T) {
	now := at("2026-05-14T08:20:00Z")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/forecast" {
			fake.Handler(func() time.Time { return now }).ServeHTTP(w, r)
			return
		}
		w.WriteHeader(500)
	}))
	defer srv.Close()
	raw, err := NewClient(all(srv.URL)).Fetch(context.Background(), 42.7, 23.32, now, Sources{})
	if err != nil || len(raw.Air) != 0 || raw.AlertsOK {
		t.Errorf("%v %+v", err, raw)
	}
}

func TestRefusals(t *testing.T) {
	status, body := 400, `{"error":true,"reason":"Latitude must be in range"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	c := NewClient(all(srv.URL))
	for _, row := range []struct {
		status     int
		body, want string
	}{{400, body, "Latitude must be"}, {429, "", "too many requests"}, {500, "<html>", "answered 500"}, {200, "<html>", "unreadable"}} {
		status, body = row.status, row.body
		if _, err := c.Search(context.Background(), "Sofia"); err == nil || !strings.Contains(err.Error(), row.want) {
			t.Errorf("%d: %v", row.status, err)
		}
	}
}

func TestSearch(t *testing.T) {
	srv := httptest.NewServer(fake.Handler(time.Now))
	defer srv.Close()
	c := NewClient(all(srv.URL))
	found, err := c.Search(context.Background(), " lon ")
	if err != nil || len(found) != 1 || found[0].Country != "United Kingdom" {
		t.Errorf("%v %+v", err, found)
	}
	found, _ = c.Search(context.Background(), "42.123, 23.5")
	if len(found) != 1 || found[0].Name != "42.12, 23.50" {
		t.Errorf("%+v", found)
	}
	if found, _ := c.Search(context.Background(), "95, 23.5"); len(found) != 0 {
		t.Errorf("not on this planet: %+v", found)
	}
}

func TestClean(t *testing.T) {
	if got := clean("a\x1b[31mb\u202ec\n"); got != "a[31mbc" {
		t.Errorf("%q", got)
	}
}
