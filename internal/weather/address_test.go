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
)

func TestAddresses(t *testing.T) {
	data, err := os.ReadFile("../../testdata/addresses.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Answer json.RawMessage
		Want   []Found
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	asked, status := []string{}, http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Query().Get("q"))
		if !strings.Contains(r.UserAgent(), "outside") {
			t.Errorf("OpenStreetMap wants to know who asks, not %q", r.UserAgent())
		}
		w.WriteHeader(status)
		_, _ = w.Write(f.Answer)
	}))
	defer srv.Close()
	c := NewClient(Services{Address: srv.URL})
	got, err := c.Addresses(context.Background(), " Baker Street & 221B ")
	if err != nil || !reflect.DeepEqual(got, f.Want) {
		t.Errorf("%v\n got %+v\nwant %+v", err, got, f.Want)
	}
	if got, err := c.Addresses(context.Background(), "ab"); got != nil || err != nil {
		t.Errorf("%v %v", got, err)
	}
	if !reflect.DeepEqual(asked, []string{"Baker Street & 221B"}) {
		t.Errorf("asked for %q", asked)
	}
	status = http.StatusForbidden
	if _, err := c.Addresses(context.Background(), "Baker Street"); err == nil || !strings.Contains(err.Error(), "the address search") {
		t.Errorf("%v", err)
	}
}
