package tui

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"git.buetow.org/outside/internal/app"
	"git.buetow.org/outside/internal/config"
	"git.buetow.org/outside/internal/fake"
	"git.buetow.org/outside/internal/places"
	"git.buetow.org/outside/internal/themes"
)

var noon = time.Date(2026, 5, 14, 8, 20, 0, 0, time.UTC) // 11:20 in Sofia

// driver plays a person at the keyboard; commands run at once.
type driver struct {
	t   *testing.T
	m   *Model
	app *app.App
}

func start(t *testing.T, names ...string) *driver {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	lipgloss.SetColorProfile(termenv.TrueColor)
	srv := httptest.NewServer(fake.Handler(func() time.Time { return noon }))
	t.Cleanup(srv.Close)
	c, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"forecast_url", "air_url", "search_url", "address_url", "alerts_url", "sensors_url", "official_url"} {
		if err := c.Set(k, srv.URL); err != nil {
			t.Fatal(err)
		}
	}
	a, err := app.Open()
	if err != nil {
		t.Fatal(err)
	}
	a.Now = func() time.Time { return noon }
	for _, n := range names {
		for _, p := range fake.Places {
			if p.Name == n {
				_ = a.Edit(func(l *places.List, now time.Time) {
					l.Add(places.New(p.Name, p.Region, p.Country, p.Lat, p.Lon), now)
				})
			}
		}
	}
	d := &driver{t, New(a, true), a}
	d.m.Update(tea.WindowSizeMsg{Width: 110, Height: 34})
	d.run(d.m.load(false))
	return d
}

// run plays a command's messages, except the clock's.
func (d *driver) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			d.run(c)
		}
	case tickMsg, tea.QuitMsg, nil:
	default:
		_, next := d.m.Update(msg)
		d.run(next)
	}
}

var special = map[string]tea.KeyType{"enter": tea.KeyEnter, "esc": tea.KeyEsc, "tab": tea.KeyTab, "backspace": tea.KeyBackspace, "down": tea.KeyDown, "shift+tab": tea.KeyShiftTab, "ctrl+o": tea.KeyCtrlO, "ctrl+u": tea.KeyCtrlU}

func (d *driver) press(keys ...string) *driver {
	for _, k := range keys {
		if t, ok := special[k]; ok {
			_, cmd := d.m.Update(tea.KeyMsg{Type: t})
			d.run(cmd)
			continue
		}
		for _, r := range k {
			_, cmd := d.m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
			d.run(cmd)
		}
	}
	return d
}

func (d *driver) screen() string { return ansi.Strip(d.m.View()) }

func (d *driver) sees(words ...string) {
	d.t.Helper()
	for _, w := range words {
		if !strings.Contains(d.screen(), w) {
			d.t.Errorf("%q is not on the screen:\n%s", w, d.screen())
		}
	}
}

func TestPage(t *testing.T) {
	d := start(t, "Sofia", "London")
	d.sees("Sofia", "London", "Yellow thunderstorm warning, from 13:00", "Overcast", "Best outside", "Air ", "Pollen", "Today", "Tomorrow", "Open-Meteo, just now")
}

func TestTime(t *testing.T) {
	d := start(t, "Sofia")
	r := d.m.now().report
	at := func(want string) {
		t.Helper()
		if got := d.m.local(r, r.Hours[d.m.hour].Time).Format("2 15"); got != want {
			t.Errorf("the cursor is at %s, want %s", got, want)
		}
	}
	at("14 11")
	for _, c := range [][2]string{{"l", "14 12"}, {"3l", "14 15"}, {"h", "14 14"}, {"j", "15 14"}, {"2j", "17 14"}, {"0", "17 00"}, {"$", "17 23"},
		{"k", "16 23"}, {"w", "17 05"}, {"b", "16 23"}, {"gg", "14 11"}, {"h", "14 11"}, {"G", "23 12"}, {"3G", "16 12"}, {"n", "14 11"}, {"10l", "14 21"}} {
		d.press(c[0])
		at(c[1])
	}
}

func TestPlaces(t *testing.T) {
	d := start(t, "Sofia", "London", "Tokyo")
	shown := func(want string) {
		t.Helper()
		if p, _ := d.m.place(); p.Name != want {
			t.Errorf("%s is shown, want %s", p.Name, want)
		}
	}
	for _, c := range [][2]string{{"tab", "London"}, {"gt", "Tokyo"}, {"gt", "Sofia"}, {"gT", "Tokyo"}, {"1gt", "Sofia"}, {"H", "Tokyo"}} {
		d.press(c[0])
		shown(c[1])
	}
	d.press("p", "gg", "J") // Sofia one down
	d.press("dd")
	d.sees("Sofia removed")
	d.press("u", "gg", "enter")
	shown("London")
	if got := d.app.Places(); len(got) != 3 || got[0].Name != "London" || got[1].Name != "Sofia" {
		t.Errorf("%+v", got)
	}
}

func TestFirstStart(t *testing.T) {
	d := start(t)
	d.sees("Welcome")
	d.press("lond", "enter", "enter")
	d.sees("London", "Today")
	d.press("/", "xyz", "enter")
	d.sees("Nothing by that name")
	d.press("esc", "/", "42.7, 23.3", "enter", "enter")
	if p, _ := d.m.place(); p.ID != "42.70,23.30" {
		t.Error(p)
	}
}

func TestCommands(t *testing.T) {
	d := start(t, "Sofia")
	d.press(":units us", "enter")
	d.sees("mph", "pm")
	d.press(":th", "tab", "sto", "tab", "enter")
	if d.m.paint.theme.Name != "storm" || d.app.Config.Get("theme") != "storm" {
		t.Error(d.m.paint.theme.Name)
	}
	d.press(":units miles", "enter")
	d.sees("units can be")
	d.press(":nope", "enter")
	d.sees("There is no command nope")
	d.press(":add tok", "enter", "enter")
	d.sees("Tokyo")
	d.press(":rm", "enter")
	d.sees("Tokyo removed")
	d.press(":q", "enter")
	if !d.m.quit {
		t.Error("still there")
	}
}

func TestThemeIsTriedAndLeft(t *testing.T) {
	d := start(t, "Sofia")
	d.press("T", "jj")
	if d.m.paint.theme.Name != "dark" {
		t.Error(d.m.paint.theme.Name)
	}
	d.press("G", "esc")
	if d.m.paint.theme.Name != "dark" || d.app.Config.Get("theme") != "system" {
		t.Error(d.m.paint.theme.Name)
	}
}

func TestPanels(t *testing.T) {
	d := start(t, "Sofia")
	d.press("enter").sees("Feels like", "Visibility", "Moon")
	d.press("l").sees("12:00: ")
	d.press("a").sees("Ozone", "µg/m³", "Pollen", "Calculated by a model")
	d.press("W").sees("Stay away from tall trees", "National weather service")
	d.press("esc").sees("Tomorrow")
	d.press("?").sees("Move in time")
	d.press("q").sees("Tomorrow")
}

// Whatever the size, the screen is exactly that size: a line too many
// scrolls the terminal and leaves the rest crooked.
func TestSizes(t *testing.T) {
	d := start(t, "Sofia", "London", "Reykjavik", "New York")
	for _, keys := range []string{"", "enter", "a", "W", "p", "/", "T", "?", ":", "M"} {
		if keys != "" {
			d.press(keys)
		}
		for _, w := range []int{20, 40, 60, 80, 100, 200} {
			for _, h := range []int{5, 12, 24, 50} {
				d.m.Update(tea.WindowSizeMsg{Width: w, Height: h})
				lines := strings.Split(d.m.View(), "\n")
				if len(lines) != h {
					t.Fatalf("%q at %dx%d: %d lines", keys, w, h, len(lines))
				}
				for _, l := range lines {
					if ansi.StringWidth(l) != w {
						t.Fatalf("%q at %dx%d: a line of %d cells: %q", keys, w, h, ansi.StringWidth(l), ansi.Strip(l))
					}
				}
			}
		}
		d.press("esc")
	}
}

func TestOffline(t *testing.T) {
	d := start(t, "Sofia")
	for _, k := range []string{"forecast_url", "air_url", "alerts_url"} {
		_ = d.app.Config.Set(k, "http://127.0.0.1:1")
	}
	a, _ := app.Open()
	later := noon.Add(5 * time.Hour)
	a.Now = func() time.Time { return later }
	m := New(a, true)
	d.m = m
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 34})
	d.run(m.load(false))
	d.sees("cannot be reached", "5 h ago", "Today", "16:20"[:2])
}

// TestShots writes the pictures of the screen for the README when asked:
// SHOTS=dir go test ./internal/tui -run Shots, then tool/shots.mjs.
func TestShots(t *testing.T) {
	dir := os.Getenv("SHOTS")
	if dir == "" {
		t.Skip()
	}
	d := start(t, "Sofia", "London", "Reykjavik", "Lisbon", "Delhi", "New York", "Tokyo")
	shot := func(name string) {
		_ = os.WriteFile(filepath.Join(dir, name+".ansi"), []byte(d.m.View()), 0o644)
	}
	d.m.Update(tea.WindowSizeMsg{Width: 108, Height: 28})
	shot("terminal-page")
	d.press("a")
	shot("terminal-air")
	d.press("enter", "l", "l")
	shot("terminal-hour")
	d.press("esc", "p")
	shot("terminal-places")
	d.press("esc", "T")
	shot("terminal-themes")
	d.press("esc", "?")
	shot("terminal-help")
	d.press("q")
	for _, th := range themes.All() {
		d.m.setTheme(th.Name)
		shot("theme-" + th.Name)
	}
}

func TestAddresses(t *testing.T) {
	d := start(t, "Sofia")
	d.press("/", "lozen")
	d.sees("Nothing by that name", "ctrl-o asks OpenStreetMap")
	d.press("ctrl+o")
	d.sees("Lozenets", "© OpenStreetMap")
	d.m.Update(foundMsg{query: "lozen"}) // the towns, late
	d.sees("Lozenets")
	d.press("enter")
	if p, _ := d.m.place(); p.ID != "42.67,23.33" || p.Lat != 42.67 {
		t.Errorf("more of an address is kept than a kilometre: %+v", p)
	}
	d.press("/", "vitosha", "ctrl+o", "enter") // as good as in the town
	d.sees("Vitosha Boulevard 15 is within about a kilometre of Sofia")
	if n := len(d.app.Places()); n != 2 {
		t.Errorf("%d places", n)
	}
}

func TestRename(t *testing.T) {
	d := start(t, "Sofia", "London")
	d.press("p", "gg", "j", "R", "ctrl+u", "name  Home", "enter")
	d.sees("London is now Home")
	if got := d.app.Places(); got[1].Name != "Home" || got[1].ID != "51.51,-0.13" || got[0].Name != "Sofia" {
		t.Errorf("%+v", got)
	}
	d.press(":name", "enter")
	d.sees("Which name?")
}

func TestSources(t *testing.T) {
	d := start(t, "Sofia", "London")
	d.press("a")
	d.sees("Calculated by a model")
	d.press(":source sensors", "enter")
	d.sees("the middle of 5 devices", "The model says")
	d.press(":pick nearest", "enter")
	d.sees("away by Sensor")
	d.press(":model ecmwf", "enter")
	if r := d.m.now().report; r == nil || r.Model != "ECMWF" {
		t.Errorf("%+v", r)
	}
	d.press("M")
	d.sees("What measures the air around Sofia", "Sensor 101", "km NE")
	d.press("G", "enter")
	d.sees("now stands for the air of Sofia", "away by Sensor 110")
	d.press("L") // the choice is for one place
	if s := d.m.now().report.Air.Source; strings.Contains(s, "Sensor 110 ") {
		t.Error(s)
	}
	d.press("H", "M")
	d.sees("✓")
	d.press("x")
	d.sees("from the source of the settings again", "away by Sensor 101")
	_ = d.app.Config.Set("waqi_token", "token")
	d.press(":source nonsense", "enter")
	d.sees("air_source can be")
}
