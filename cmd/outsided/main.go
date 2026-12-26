// outsided is the server: the web version of Outside and the place where
// the list of places of all clients comes together. It is configured by
// its environment (docs/server.md).
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"git.buetow.org/outside/internal/server"
	"git.buetow.org/outside/internal/version"
	"git.buetow.org/outside/internal/weather"
)

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func main() {
	log.SetFlags(0) // the container runtime writes the time
	s, err := server.New(server.Config{
		Password:   os.Getenv("OUTSIDE_PASSWORD"),
		Data:       env("OUTSIDE_DATA", "/data"),
		Version:    version.Version,
		TrustProxy: os.Getenv("OUTSIDE_TRUST_PROXY") == "true",
		Services: weather.Services{Forecast: os.Getenv("OUTSIDE_FORECAST_URL"), Air: os.Getenv("OUTSIDE_AIR_URL"),
			Search: os.Getenv("OUTSIDE_SEARCH_URL"), Address: os.Getenv("OUTSIDE_ADDRESS_URL"), Alerts: os.Getenv("OUTSIDE_ALERTS_URL"),
			Sensors: os.Getenv("OUTSIDE_SENSORS_URL"), Official: os.Getenv("OUTSIDE_OFFICIAL_URL"), Token: os.Getenv("OUTSIDE_WAQI_TOKEN")},
		Tiles: os.Getenv("OUTSIDE_TILES_URL"),
	})
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{Addr: env("OUTSIDE_LISTEN", ":8080"), Handler: s.Handler(),
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 2 * time.Minute}
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go func() {
		<-stop.Done()
		ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		_ = srv.Shutdown(ctx)
	}()
	log.Printf("outsided %s listens on %s", version.Version, srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
