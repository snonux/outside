// Package server is the web version of Outside: the page, the reports
// the page shows, and the list of places the other clients keep in step
// with. The contract is docs/API.md.
package server

import (
	"cmp"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"math"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"git.buetow.org/outside/internal/places"
	"git.buetow.org/outside/internal/remote"
	"git.buetow.org/outside/internal/weather"
	"git.buetow.org/outside/shared"
	"git.buetow.org/outside/web"
)

// Config is what the server is started with.
type Config struct {
	Password string
	Data     string // directory of the places
	Services weather.Services
	Version  string
	Tiles    string // where the pictures of the map are from; empty: OpenStreetMap
	// TrustProxy: count wrong passwords by the address the reverse proxy
	// names (X-Real-Ip) and not by the proxy's own.
	TrustProxy bool
	Now        func() time.Time
}

const (
	fresh     = 15 * time.Minute
	keepRaw   = 24 * time.Hour
	maxCached = 300
)

// Server answers the requests.
type Server struct {
	cfg    Config
	client *weather.Client
	guard  guard

	placesMu sync.Mutex

	cacheMu sync.Mutex
	cache   map[string]*entry

	tiles tiles
}

// entry is one place's forecast from one choice of sources; its lock lets only one of several
// requests for the same place ask the service.
type entry struct {
	mu  sync.Mutex
	raw *weather.Raw
}

// New checks the configuration.
func New(cfg Config) (*Server, error) {
	if len(cfg.Password) < 12 {
		return nil, errors.New("OUTSIDE_PASSWORD must be set to at least 12 characters")
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	s := &Server{cfg: cfg, client: weather.NewClient(cfg.Services), cache: map[string]*entry{}}
	s.guard.now = cfg.Now
	s.tiles = tiles{address: cmp.Or(cfg.Tiles, defaultTiles), http: s.client.HTTP, now: cfg.Now}
	if _, err := places.Load(s.file()); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Server) file() string { return filepath.Join(s.cfg.Data, "places.json") }

// Handler is the whole server.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok\n")) })
	for name, data := range map[string][]byte{"themes": shared.Themes, "sources": shared.Sources} {
		mux.HandleFunc("GET /shared/"+name+".json", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(data)
		})
	}
	mux.Handle("GET /js/", http.StripPrefix("/js/", files(web.Scripts())))
	mux.Handle("/", files(web.Static()))
	mux.HandleFunc("GET /api/info", s.private(s.info))
	mux.HandleFunc("POST /api/sync", s.private(s.sync))
	mux.HandleFunc("GET /api/report", s.private(s.report))
	mux.HandleFunc("GET /api/search", s.private(s.find(s.client.Search)))
	mux.HandleFunc("GET /api/addresses", s.private(s.find(s.client.Addresses)))
	mux.HandleFunc("GET /api/stations", s.private(s.stations))
	mux.HandleFunc("GET /api/station", s.private(s.station))
	mux.HandleFunc("GET /api/tile/{z}/{x}/{y}", s.private(s.tiles.serve))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) { fail(w, http.StatusNotFound, "there is no such request") })
	return headers(mux)
}

// headers are the same for every answer. The page loads nothing from
// anywhere else, and the policy holds it to that.
func headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; connect-src 'self'; manifest-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "geolocation=(self), camera=(), microphone=()")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		} else {
			h.Set("Cache-Control", "no-cache")
		}
		next.ServeHTTP(w, r)
	})
}

func files(dir fs.FS) http.Handler { return http.FileServerFS(dir) }

func (s *Server) private(next http.HandlerFunc) http.HandlerFunc {
	want := sha256.Sum256([]byte(s.cfg.Password))
	return func(w http.ResponseWriter, r *http.Request) {
		who := s.source(r)
		if !s.guard.allowed(who) {
			w.Header().Set("Retry-After", "60")
			fail(w, http.StatusTooManyRequests, "too many wrong passwords, wait a minute")
			return
		}
		got := sha256.Sum256([]byte(r.Header.Get(remote.Header)))
		if subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			// A page that has no password yet asks without one: no guess.
			if r.Header.Get(remote.Header) != "" {
				s.guard.wrong(who)
			}
			fail(w, http.StatusUnauthorized, "the password is not right")
			return
		}
		next(w, r)
	}
}

func (s *Server) source(r *http.Request) string {
	if s.cfg.TrustProxy {
		if ip := net.ParseIP(r.Header.Get("X-Real-Ip")); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// guard slows down guessing: ten wrong passwords a source, then one more
// every six seconds.
type guard struct {
	mu    sync.Mutex
	now   func() time.Time
	count map[string]float64
	seen  map[string]time.Time
}

const (
	guesses   = 10
	perSecond = 1.0 / 6
)

// left is what a source has on its account; the lock is held.
func (g *guard) left(who string) float64 {
	at, ok := g.seen[who]
	if !ok {
		return guesses
	}
	return math.Min(guesses, g.count[who]+g.now().Sub(at).Seconds()*perSecond)
}

func (g *guard) allowed(who string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.left(who) >= 1
}

func (g *guard) wrong(who string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.count == nil || len(g.count) > 10000 {
		g.count, g.seen = map[string]float64{}, map[string]time.Time{}
	}
	g.count[who], g.seen[who] = g.left(who)-1, g.now()
}

func (s *Server) info(w http.ResponseWriter, _ *http.Request) {
	reply(w, map[string]any{"name": "outside", "version": s.cfg.Version, "api": 1, "official": s.cfg.Services.Token != ""})
}

// sync takes a client's list, brings it together with the server's and
// sends the result back.
func (s *Server) sync(w http.ResponseWriter, r *http.Request) {
	var sent places.List
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&sent); err != nil {
		fail(w, http.StatusBadRequest, "the list of places cannot be read")
		return
	}
	s.placesMu.Lock()
	defer s.placesMu.Unlock()
	mine, err := places.Load(s.file())
	if err != nil {
		log.Print(err)
		fail(w, http.StatusInternalServerError, "the server cannot read its places")
		return
	}
	merged, err := places.Accept(mine.All, sent.All, s.cfg.Now())
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	result := places.List{All: merged}
	if err := result.Save(s.file()); err != nil {
		log.Print(err)
		fail(w, http.StatusInternalServerError, "the server cannot save the places")
		return
	}
	reply(w, result)
}

func (s *Server) report(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lat, lon, ok := weather.ParseCoords(q.Get("lat") + "," + q.Get("lon"))
	if !ok {
		fail(w, http.StatusBadRequest, "lat and lon are needed")
		return
	}
	raw, err := s.fetch(r.Context(), lat, lon, sourcesOf(q), q.Get("fresh") == "1")
	if raw == nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	report, err := weather.Build(raw, s.cfg.Now(), optionsOf(q))
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	reply(w, report)
}

func optionsOf(q url.Values) weather.Options {
	return weather.Options{Units: q.Get("units"), Index: q.Get("index"), Sensitive: q.Get("sensitive") == "1", Pick: q.Get("pick")}
}

func sourcesOf(q url.Values) weather.Sources {
	return weather.Sources{Model: q.Get("model"), Air: q.Get("air"), Station: q.Get("station")}.Known()
}

// fetch keeps the forecasts in memory. An older one is better than none
// when the service is away; the report says how old it is.
func (s *Server) fetch(ctx context.Context, lat, lon float64, src weather.Sources, force bool) (*weather.Raw, error) {
	e := s.entry(fmt.Sprint(places.IDOf(lat, lon), src))
	e.mu.Lock()
	defer e.mu.Unlock()
	now := s.cfg.Now()
	if e.raw != nil {
		age := now.Sub(time.Unix(e.raw.Fetched, 0))
		if age < time.Minute || (!force && age < fresh) {
			return e.raw, nil
		}
	}
	// Not the request's context: the next one wants the answer as well.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
	defer cancel()
	raw, err := s.client.Fetch(ctx, lat, lon, now, src)
	if err != nil {
		if e.raw != nil && now.Sub(time.Unix(e.raw.Fetched, 0)) < keepRaw {
			return e.raw, nil
		}
		return nil, err
	}
	if len(raw.Air) == 0 && e.raw != nil {
		raw.Air = e.raw.Air
	}
	e.raw = raw
	return raw, nil
}

func (s *Server) entry(id string) *entry {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	e := s.cache[id]
	if e == nil {
		if len(s.cache) >= maxCached {
			clear(s.cache)
		}
		e = &entry{}
		s.cache[id] = e
	}
	return e
}

// find answers with what one of the two searches finds.
func (s *Server) find(search func(context.Context, string) ([]weather.Found, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("q")
		if len(query) > 200 {
			fail(w, http.StatusBadRequest, "that is too long for the name of a place")
			return
		}
		found, err := search(r.Context(), query)
		if err != nil {
			fail(w, http.StatusBadGateway, err.Error())
			return
		}
		if found == nil {
			found = []weather.Found{}
		}
		reply(w, map[string]any{"results": found})
	}
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
