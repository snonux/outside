// The stand-in weather services as a server (`just fake`), and the
// writer of the files in testdata/ the Go and the Dart tests share.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"git.buetow.org/outside/internal/fake"
	"git.buetow.org/outside/internal/server"
	"git.buetow.org/outside/internal/weather"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:18581", "address to listen on")
	at := flag.String("at", "", "stop the time at this moment (RFC 3339)")
	write := flag.String("write", "", "write the shared test data into this directory and exit")
	dev := flag.String("dev", "", "also run the Outside server at this address, asking these services; its password is dev-password")
	flag.Parse()
	now := time.Now
	if *at != "" {
		t, err := time.Parse(time.RFC3339, *at)
		if err != nil {
			log.Fatal(err)
		}
		now = func() time.Time { return t }
	}
	if *write != "" {
		if err := writeAll(*write, now()); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *dev != "" {
		go func() { log.Fatal(runServer(*dev, "http://"+*addr, now)) }()
	}
	fmt.Println("the weather services, made up: http://" + *addr)
	log.Fatal(http.ListenAndServe(*addr, fake.Handler(now)))
}

// runServer is the real server with the made-up services and, with -at,
// a stopped clock. Its places are gone when it ends.
func runServer(addr, services string, now func() time.Time) error {
	dir, err := os.MkdirTemp("", "outside-dev-")
	if err != nil {
		return err
	}
	s, err := server.New(server.Config{Password: "dev-password", Data: dir, Version: "dev", Now: now,
		Services: weather.Services{Forecast: services, Air: services, Search: services, Address: services, Alerts: services, Sensors: services, Official: services, Token: "token"}, Tiles: services + "/tile/{z}/{x}/{y}.png"})
	if err != nil {
		return err
	}
	fmt.Println("Outside: http://" + addr + "  password: dev-password")
	return http.ListenAndServe(addr, s.Handler())
}

func writeAll(dir string, now time.Time) error {
	for _, p := range fake.Places {
		raw := map[string]any{"fetched": now.Unix(), "forecast": fake.Forecast(p.Lat, p.Lon, now), "air": fake.Air(p.Lat, p.Lon, now), "alerts_ok": true}
		data, err := json.Marshal(raw)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "raw_"+strings.ToLower(strings.ReplaceAll(p.Name, " ", "-"))+".json"), data, 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dir, "warning.xml"), []byte(fake.Warning(fake.Places[0].Lat, fake.Places[0].Lon, now)), 0o644)
}
