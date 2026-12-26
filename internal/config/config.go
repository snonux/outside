// Package config is the terminal client's one settings file:
// ~/.config/outside/config.toml, flat `key = "value"` lines. Everything
// in it is optional.
package config

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.buetow.org/outside/internal/places"
	"git.buetow.org/outside/internal/themes"
	"git.buetow.org/outside/internal/weather"
)

// Config is the settings, by the names they have in the file.
type Config struct {
	values map[string]string
	path   string
}

// Choices are the settings with a fixed set of values, the default
// first.
var Choices = map[string][]string{
	"units":     {"metric", "metric-ms", "uk", "us"},
	"air_index": {"auto", "eu", "us"},
	"sensitive": {"no", "yes"},
	"theme":     themes.Names(),
	// Where the numbers are from (shared/sources.json).
	"weather_model": weather.Keys(weather.Sourced.Models),
	"air_source":    weather.Keys(weather.Sourced.Air),
	"air_pick":      weather.Keys(weather.Sourced.Picks),
}

var free = []string{"server", "password", "password_cmd", "forecast_url", "air_url", "search_url", "address_url", "alerts_url", "sensors_url", "official_url", "waqi_token"}

// Dir is where the file lives.
func Dir() string { return filepath.Join(xdg("XDG_CONFIG_HOME", ".config"), "outside") }

// StateDir is where the places and the last forecasts are kept.
func StateDir() string {
	return filepath.Join(xdg("XDG_STATE_HOME", filepath.Join(".local", "state")), "outside")
}

func xdg(env, fallback string) string {
	if d := os.Getenv(env); d != "" {
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(home, fallback)
}

// Load reads the file; none is all defaults. An unknown key or value is
// an error: a typo should not quietly do nothing.
func Load() (*Config, error) {
	c := &Config{values: map[string]string{}, path: filepath.Join(Dir(), "config.toml")}
	data, err := os.ReadFile(c.path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	for n := 1; sc.Scan(); n++ {
		key, value, err := parseLine(sc.Text())
		if err == nil && key != "" {
			err = check(key, value)
		}
		if err != nil {
			return nil, fmt.Errorf("%s, line %d: %w", c.path, n, err)
		}
		if key != "" {
			c.values[key] = value
		}
	}
	return c, sc.Err()
}

// parseLine reads `key = "value"`, with a comment behind it if need be.
func parseLine(line string) (key, value string, err error) {
	line = strings.TrimSpace(line)
	if line == "" || line[0] == '#' {
		return "", "", nil
	}
	key, rest, ok := strings.Cut(line, "=")
	rest = strings.TrimSpace(rest)
	if !ok || rest == "" {
		return "", "", errors.New(`expected key = "value"`)
	}
	quoted := ""
	if rest[0] == '\'' {
		end := strings.IndexByte(rest[1:], '\'')
		if end < 0 {
			return "", "", errors.New("the closing quote is missing")
		}
		quoted, value = rest[:end+2], rest[1:end+1]
	} else {
		if quoted, err = strconv.QuotedPrefix(rest); err != nil || quoted[0] != '"' {
			return "", "", errors.New("the value must be a quoted string")
		}
		value, _ = strconv.Unquote(quoted)
	}
	if tail := strings.TrimSpace(rest[len(quoted):]); tail != "" && tail[0] != '#' {
		return "", "", errors.New("unexpected text behind the value")
	}
	return strings.TrimSpace(key), value, nil
}

func check(key, value string) error {
	if slices.Contains(free, key) {
		return nil
	}
	allowed, ok := Choices[key]
	if !ok {
		return fmt.Errorf("unknown setting %q", key)
	}
	if !slices.Contains(allowed, value) {
		return fmt.Errorf("%s can be %s", key, strings.Join(allowed, ", "))
	}
	return nil
}

// Get is a setting's value, or its default.
func (c *Config) Get(key string) string {
	if v := c.values[key]; v != "" {
		return v
	}
	if allowed := Choices[key]; len(allowed) > 0 {
		return allowed[0]
	}
	return ""
}

// Set changes a setting and writes its line in the file; comments and
// the other lines stay as they are. An empty value removes it.
func (c *Config) Set(key, value string) error {
	if value != "" || !slices.Contains(free, key) {
		if err := check(key, value); err != nil {
			return err
		}
	}
	data, err := os.ReadFile(c.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	lines := []string{}
	done := value == ""
	for _, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		if k, _, _ := parseLine(line); k == key {
			if done {
				continue
			}
			line, done = key+" = "+strconv.Quote(value), true
		}
		lines = append(lines, line)
	}
	if !done {
		lines = append(lines, key+" = "+strconv.Quote(value))
	}
	c.values[key] = value
	return places.WriteFile(c.path, []byte(strings.TrimLeft(strings.Join(lines, "\n"), "\n")+"\n"))
}

// Options are the settings a report depends on.
func (c *Config) Options() weather.Options {
	return weather.Options{Units: c.Get("units"), Index: c.Get("air_index"), Sensitive: c.Get("sensitive") == "yes", Pick: c.Get("air_pick")}
}

// Services are the addresses of the weather services.
func (c *Config) Services() weather.Services {
	return weather.Services{Forecast: c.Get("forecast_url"), Air: c.Get("air_url"), Search: c.Get("search_url"), Address: c.Get("address_url"), Alerts: c.Get("alerts_url"),
		Sensors: c.Get("sensors_url"), Official: c.Get("official_url"), Token: c.Get("waqi_token")}
}

// Password is the server's: from $OUTSIDE_PASSWORD, the file, or the
// command that prints it (a password manager).
func (c *Config) Password() (string, error) {
	if p := os.Getenv("OUTSIDE_PASSWORD"); p != "" {
		return p, nil
	}
	if p := c.Get("password"); p != "" {
		return p, nil
	}
	command := c.Get("password_cmd")
	if command == "" {
		return "", nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "sh", "-c", command).Output()
	if err != nil {
		return "", errors.New("password_cmd failed")
	}
	return strings.TrimSpace(string(out)), nil
}
