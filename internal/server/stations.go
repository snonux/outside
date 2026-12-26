package server

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.buetow.org/outside/internal/weather"
)

// stations are the devices on a part of the map, on the scale asked for.
func (s *Server) stations(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	box, ok := weather.ParseBox(q.Get("box"))
	if !ok {
		fail(w, http.StatusBadRequest, "box has to be south,west,north,east")
		return
	}
	found, err := s.client.Stations(r.Context(), q.Get("network"), box)
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	out := []weather.Reading{}
	for _, station := range found {
		out = append(out, weather.ReadingOf(station, optionsOf(q)))
	}
	reply(w, map[string]any{"stations": out})
}

// station is one device with all it measures.
func (s *Server) station(w http.ResponseWriter, r *http.Request) {
	station, err := s.client.Station(r.Context(), r.URL.Query().Get("id"))
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	reply(w, weather.ReadingOf(station, optionsOf(r.URL.Query())))
}

// defaultTiles are OpenStreetMap's own. Their rules
// (https://operations.osmfoundation.org/policies/tiles/) want a program
// that says who it is, keeps what it got for a week, and shows the
// credit, which the page does.
const defaultTiles = "https://tile.openstreetmap.org/{z}/{x}/{y}.png"

const (
	keepTile = 7 * 24 * time.Hour
	maxTiles = 400 // some 10 MB
	maxZoom  = 19
)

// tiles hands the pictures of the map on. The page loads nothing from
// anywhere else, so OpenStreetMap sees this server and not who looks at
// which place.
type tiles struct {
	address string
	http    *http.Client
	now     func() time.Time

	mu   sync.Mutex
	kept map[string]tile
}

type tile struct {
	data []byte
	kind string
	at   time.Time
}

func (t *tiles) serve(w http.ResponseWriter, r *http.Request) {
	z, err1 := strconv.Atoi(r.PathValue("z"))
	x, err2 := strconv.Atoi(r.PathValue("x"))
	y, err3 := strconv.Atoi(r.PathValue("y"))
	if err1 != nil || err2 != nil || err3 != nil || z < 0 || z > maxZoom || x < 0 || y < 0 || x >= 1<<z || y >= 1<<z {
		fail(w, http.StatusBadRequest, "there is no such part of the map")
		return
	}
	got, err := t.get(r.Context(), z, x, y)
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	w.Header().Set("Content-Type", got.kind)
	w.Header().Set("Cache-Control", "private, max-age=604800")
	_, _ = w.Write(got.data)
}

func (t *tiles) get(ctx context.Context, z, x, y int) (tile, error) {
	key := fmt.Sprintf("%d/%d/%d", z, x, y)
	t.mu.Lock()
	old, ok := t.kept[key]
	t.mu.Unlock()
	if ok && t.now().Sub(old.at) < keepTile {
		return old, nil
	}
	got, err := t.fetch(ctx, strings.NewReplacer("{z}", strconv.Itoa(z), "{x}", strconv.Itoa(x), "{y}", strconv.Itoa(y)).Replace(t.address))
	if err != nil {
		if ok {
			return old, nil // streets hardly move
		}
		return tile{}, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.kept == nil || len(t.kept) >= maxTiles {
		t.kept = map[string]tile{}
	}
	t.kept[key] = got
	return got, nil
}

func (t *tiles) fetch(ctx context.Context, address string) (tile, error) {
	failed := func(why string) (tile, error) { return tile{}, fmt.Errorf("the map %s", why) }
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return failed("has no valid address")
	}
	req.Header.Set("User-Agent", weather.UserAgent)
	res, err := t.http.Do(req)
	if err != nil {
		return failed("cannot be reached")
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	kind := res.Header.Get("Content-Type")
	// Only pictures: this answer comes from this server's own address.
	if err != nil || res.StatusCode != http.StatusOK || (kind != "image/png" && kind != "image/jpeg" && kind != "image/webp") {
		return failed(fmt.Sprintf("answered %d", res.StatusCode))
	}
	return tile{data, kind, t.now()}, nil
}
