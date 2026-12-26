package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"git.buetow.org/outside/internal/places"
	"git.buetow.org/outside/internal/weather"
)

// The devices that measure: which one is chosen for a place, and those
// around it. The choice stays on this machine; the list of places that
// goes to the server knows nothing of it.

func (a *App) pinsFile() string { return filepath.Join(a.dir, "stations.json") }

func readPins(path string) map[string]string {
	pins := map[string]string{}
	if data, err := os.ReadFile(path); err == nil {
		// A broken file is no reason not to start: it holds a choice that
		// is made again with one key.
		_ = json.Unmarshal(data, &pins)
	}
	return pins
}

// Pin chooses a device for a place; an empty one leaves it to the
// settings again.
func (a *App) Pin(p places.Place, station string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.pins[p.ID] = station; station == "" {
		delete(a.pins, p.ID)
	}
	data, err := json.Marshal(a.pins)
	if err != nil {
		return err
	}
	return places.WriteFile(a.pinsFile(), data)
}

// Sources are those of the settings, and the device chosen for a place.
func (a *App) Sources(p places.Place) weather.Sources {
	a.mu.Lock()
	defer a.mu.Unlock()
	return weather.Sources{Model: a.Config.Get("weather_model"), Air: a.Config.Get("air_source"), Station: a.pins[p.ID]}.Known()
}

// Devices are what measures around a place, the nearest first: the
// sensors of citizens and, with a token, the official stations.
func (a *App) Devices(ctx context.Context, p places.Place) ([]weather.Reading, error) {
	networks := []string{"sensors"}
	if a.Config.Get("waqi_token") != "" {
		networks = append(networks, "official")
	}
	const north, east = 0.08, 0.12 // some nine kilometres each way
	box := weather.Box{max(-90, p.Lat-north), max(-180, p.Lon-east), min(90, p.Lat+north), min(180, p.Lon+east)}
	found, errs := make([][]weather.Station, len(networks)), make([]error, len(networks))
	var wg sync.WaitGroup
	for i, n := range networks {
		wg.Go(func() { found[i], errs[i] = a.client.Stations(ctx, n, box) })
	}
	wg.Wait()
	all := []weather.Station{}
	for _, f := range found {
		all = append(all, f...)
	}
	out := []weather.Reading{}
	for _, s := range weather.ByDistance(all, p.Lat, p.Lon) {
		out = append(out, weather.ReadingOf(s, a.Config.Options()))
	}
	return out, errors.Join(errs...)
}
