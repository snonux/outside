// Package app is what the terminal screen and the commands have in
// common: the settings, the places and the last forecasts of this
// machine. It works without a server; with one, the places are kept in
// step.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"git.buetow.org/outside/internal/config"
	"git.buetow.org/outside/internal/places"
	"git.buetow.org/outside/internal/remote"
	"git.buetow.org/outside/internal/weather"
)

// Fresh is how long a forecast is used without asking again. The models
// are run every few hours; this is for the current values.
const Fresh = 15 * time.Minute

// App is the state of this machine. Its methods may be called from
// several goroutines.
type App struct {
	Config *config.Config
	Now    func() time.Time

	client *weather.Client
	dir    string
	mu     sync.Mutex
	list   *places.List
	pins   map[string]string // the device chosen for a place
}

// Open reads the settings and the places.
func Open() (*App, error) {
	c, err := config.Load()
	if err != nil {
		return nil, err
	}
	a := &App{Config: c, Now: time.Now, client: weather.NewClient(c.Services()), dir: config.StateDir()}
	if a.list, err = places.Load(a.placesFile()); err != nil {
		return nil, err
	}
	a.pins = readPins(a.pinsFile())
	return a, nil
}

func (a *App) placesFile() string { return filepath.Join(a.dir, "places.json") }

func (a *App) cacheFile(id string) string {
	return filepath.Join(a.dir, "forecasts", strings.ReplaceAll(id, ",", "_")+".json")
}

// Places are the saved places in their order.
func (a *App) Places() []places.Place {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.list.Shown()
}

// Edit changes the list and saves it.
func (a *App) Edit(change func(l *places.List, now time.Time)) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	// Another terminal may have changed the file meanwhile.
	if disk, err := places.Load(a.placesFile()); err == nil {
		a.list.All = places.Merge(a.list.All, disk.All)
	}
	change(a.list, a.Now())
	return a.list.Save(a.placesFile())
}

// Find is a saved place by its number, or by the beginning of its name.
func (a *App) Find(what string) (places.Place, bool) {
	what = strings.ToLower(strings.TrimSpace(what))
	for _, p := range a.Places() {
		if what != "" && strings.HasPrefix(strings.ToLower(p.Name), what) {
			return p, true
		}
	}
	return places.Place{}, false
}

// Search looks for places by name.
func (a *App) Search(ctx context.Context, query string) ([]weather.Found, error) {
	return a.client.Search(ctx, query)
}

// Addresses looks for streets, districts and houses. See
// weather.Client.Addresses for when it may be asked.
func (a *App) Addresses(ctx context.Context, query string) ([]weather.Found, error) {
	return a.client.Addresses(ctx, query)
}

// Kept is the last forecast of a place on this machine, or nil.
func (a *App) Kept(id string) *weather.Raw {
	data, err := os.ReadFile(a.cacheFile(id))
	if err != nil {
		return nil
	}
	raw := &weather.Raw{}
	if json.Unmarshal(data, raw) != nil {
		return nil
	}
	return raw
}

// Fetch gets the forecast of a place: the kept one while it is fresh
// (unless force), otherwise a new one. When the services cannot be
// reached it returns the kept one together with the error.
func (a *App) Fetch(ctx context.Context, p places.Place, force bool) (*weather.Raw, error) {
	kept := a.Kept(p.ID)
	now := a.Now()
	src := a.Sources(p)
	if !force && kept != nil && kept.Sources == src && now.Sub(time.Unix(kept.Fetched, 0)).Abs() < Fresh {
		return kept, nil
	}
	raw, err := a.client.Fetch(ctx, p.Lat, p.Lon, now, src)
	if err != nil {
		return kept, err
	}
	if len(raw.Air) == 0 && kept != nil && kept.Sources.Air == src.Air {
		raw.Air = kept.Air // its hours are still right, if a bit older
	}
	data, err := json.Marshal(raw)
	if err == nil {
		err = places.WriteFile(a.cacheFile(p.ID), data)
	}
	if err != nil {
		return raw, errors.New("the forecast could not be saved: " + err.Error())
	}
	return raw, nil
}

// Report makes the report of a forecast for now.
func (a *App) Report(raw *weather.Raw) (*weather.Report, error) {
	return weather.Build(raw, a.Now(), a.Config.Options())
}

// HasServer says whether the places are to be kept in step with a server.
func (a *App) HasServer() bool { return a.Config.Get("server") != "" }

// Sync brings the places and the server's together. Without a server it
// does nothing.
func (a *App) Sync(ctx context.Context) error {
	if !a.HasServer() {
		return nil
	}
	password, err := a.Config.Password()
	if err != nil {
		return err
	}
	c, err := remote.New(a.Config.Get("server"), password)
	if err != nil {
		return err
	}
	return a.SyncWith(ctx, c)
}

// SyncWith is Sync with a server that is not in the settings yet.
func (a *App) SyncWith(ctx context.Context, c *remote.Client) error {
	a.mu.Lock()
	sent := append([]places.Place{}, a.list.All...)
	a.mu.Unlock()
	answer, err := c.Sync(ctx, sent)
	if err != nil {
		return err
	}
	return a.Edit(func(l *places.List, _ time.Time) { l.Adopt(answer, sent) })
}
