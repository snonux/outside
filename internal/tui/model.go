// Package tui is the screen of the terminal client: one page per place,
// moved about in with vi's keys.
package tui

import (
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"git.buetow.org/outside/internal/app"
	"git.buetow.org/outside/internal/places"
	"git.buetow.org/outside/internal/themes"
	"git.buetow.org/outside/internal/weather"
)

// mode is what has the keyboard.
type mode int

const (
	modeView mode = iota
	modePlaces
	modeSearch
	modeCommand
	modeTheme
	modeHelp
	modeDevices
)

// panel is what the lower half shows instead of the days.
type panel int

const (
	panelDays panel = iota
	panelHour
	panelAir
	panelAlerts
)

// forecast is what is known about one place.
type forecast struct {
	raw     *weather.Raw
	report  *weather.Report
	err     string
	loading bool
}

// Model is the state of the screen.
type Model struct {
	app    *app.App
	places []places.Place
	at     int // the place shown
	data   map[string]*forecast
	w, h   int
	dark   bool
	paint  paint

	mode   mode
	panel  panel
	hour   int // the cursor: an index into the report's hours
	scroll int // first line of the help or of a panel that is too long
	count  string
	prefix string // the first key of gg, gt, dd

	list    int // cursor of the list of places, of themes or of devices
	devices []weather.Reading
	asking  bool           // for the devices
	removed []places.Place // for u
	input   []rune         // the search or the command
	caret   int
	found   []weather.Found
	asked   string // the query found belongs to
	streets bool   // found are addresses, from OpenStreetMap
	pick    int
	was     string // the theme before the choice

	message string
	failed  bool // the message is an error
	synced  string
	quit    bool
}

type (
	loadedMsg struct {
		id  string
		raw *weather.Raw
		err error
	}
	foundMsg struct {
		query   string
		found   []weather.Found
		streets bool
		err     error
	}
	searchMsg struct{ query string } // typing has paused
	syncedMsg struct {
		err   error
		asked bool // by hand: say so when it is done
	}
	tickMsg struct{}
)

// New makes the screen.
func New(a *app.App, dark bool) *Model {
	m := &Model{app: a, places: a.Places(), data: map[string]*forecast{}, dark: dark, w: 80, h: 24}
	m.setTheme(a.Config.Get("theme"))
	if len(m.places) == 0 {
		m.mode = modeSearch
	}
	return m
}

func (m *Model) setTheme(name string) {
	if t, ok := themes.Find(name, m.dark); ok {
		m.paint = paint{t}
	}
}

// Init loads the first place, and lets the server have its say.
func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.load(false), m.sync(false), tick())
}

func tick() tea.Cmd {
	return tea.Tick(time.Minute, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m *Model) place() (places.Place, bool) {
	if m.at < 0 || m.at >= len(m.places) {
		return places.Place{}, false
	}
	return m.places[m.at], true
}

// now is the forecast of the place shown; never nil.
func (m *Model) now() *forecast {
	if p, ok := m.place(); ok && m.data[p.ID] != nil {
		return m.data[p.ID]
	}
	return &forecast{}
}

// load shows what is kept at once and asks for something newer.
func (m *Model) load(force bool) tea.Cmd {
	p, ok := m.place()
	if !ok {
		return nil
	}
	return m.loadPlace(p, force)
}

func (m *Model) loadPlace(p places.Place, force bool) tea.Cmd {
	f := m.data[p.ID]
	if f == nil {
		f = &forecast{raw: m.app.Kept(p.ID)}
		m.data[p.ID] = f
		m.build(p.ID)
	}
	if f.loading {
		return nil
	}
	f.loading = true
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		raw, err := m.app.Fetch(ctx, p, force)
		return loadedMsg{p.ID, raw, err}
	}
}

// build makes a place's report anew: after a fetch, a change of the
// units, or because time has gone by.
func (m *Model) build(id string) {
	f := m.data[id]
	if f == nil || f.raw == nil {
		return
	}
	shown := false
	if p, ok := m.place(); ok {
		shown = p.ID == id
	}
	at := int64(0)
	if f.report != nil && shown && m.hour < len(f.report.Hours) && m.hour != f.report.NowIndex {
		at = f.report.Hours[m.hour].Time
	}
	r, err := m.app.Report(f.raw)
	if err != nil {
		f.report, f.err = nil, err.Error()
		return
	}
	f.report = r
	if shown {
		m.hour = r.NowIndex
		for i, h := range r.Hours {
			if h.Time == at && i > r.NowIndex {
				m.hour = i // the cursor stays on its hour
			}
		}
	}
}

func (m *Model) buildAll() {
	for id := range m.data {
		m.build(id)
	}
}

// show goes to a place.
func (m *Model) show(i int) tea.Cmd {
	if len(m.places) == 0 {
		m.at = 0
		return nil
	}
	m.at = ((i % len(m.places)) + len(m.places)) % len(m.places)
	m.scroll = 0
	if m.panel == panelAlerts {
		m.panel = panelDays
	}
	cmd := m.load(false)
	if r := m.now().report; r != nil {
		m.hour = r.NowIndex
	}
	return cmd
}

// edit changes the list of places, saves it and tells the server.
func (m *Model) edit(change func(l *places.List, now time.Time)) tea.Cmd {
	if err := m.app.Edit(change); err != nil {
		m.fail(err.Error())
	}
	m.refreshPlaces()
	return m.sync(false)
}

// refreshPlaces reads the list again and stays with the place shown.
func (m *Model) refreshPlaces() {
	old, had := m.place()
	m.places = m.app.Places()
	for i, p := range m.places {
		if had && p.ID == old.ID {
			m.at = i
		}
	}
	m.at = min(m.at, max(0, len(m.places)-1))
	m.list = min(m.list, max(0, len(m.places)-1))
}

func (m *Model) sync(asked bool) tea.Cmd {
	if !m.app.HasServer() {
		if asked {
			m.fail("No server is set: :server https://… , or outside login")
		}
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return syncedMsg{m.app.Sync(ctx), asked}
	}
}

func (m *Model) say(s string)  { m.message, m.failed = s, false }
func (m *Model) fail(s string) { m.message, m.failed = s, true }

// Update takes one event.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyMsg:
		return m, m.key(msg)
	case tea.MouseMsg:
		return m, m.wheel(msg)
	case loadedMsg:
		return m, m.loaded(msg)
	case searchMsg:
		return m, m.searchNow(msg.query)
	case foundMsg:
		// Towns that arrive after the addresses for the same words (ctrl-o
		// just after typing) do not take their place.
		late := !msg.streets && m.streets && m.asked == msg.query
		if msg.query == m.query() && !late {
			m.found, m.asked, m.streets, m.pick = msg.found, msg.query, msg.streets, 0
			m.message = ""
			if msg.err != nil {
				m.fail(msg.err.Error())
			}
		}
	case devicesMsg:
		m.devicesFound(msg)
	case syncedMsg:
		return m, m.syncDone(msg)
	case tickMsg:
		m.buildAll()
		return m, tea.Batch(m.load(false), tick())
	}
	return m, nil
}

func (m *Model) loaded(msg loadedMsg) tea.Cmd {
	f := m.data[msg.id]
	if f == nil {
		return nil
	}
	f.loading, f.err = false, ""
	if msg.err != nil {
		f.err = msg.err.Error()
	}
	if msg.raw != nil {
		f.raw = msg.raw
		m.build(msg.id)
	}
	return nil
}

func (m *Model) syncDone(msg syncedMsg) tea.Cmd {
	if msg.err != nil {
		// Away from home the server is often not there; that is no
		// reason to interrupt. A line in the corner says it.
		m.synced = "not synced: " + msg.err.Error()
		if msg.asked {
			m.fail(msg.err.Error())
		}
		return nil
	}
	m.synced = "synced"
	if msg.asked {
		m.say("Places are in step with the server")
	}
	empty := len(m.places) == 0
	m.refreshPlaces()
	if empty && len(m.places) > 0 && m.mode == modeSearch && len(m.input) == 0 {
		m.mode = modeView
	}
	return m.load(false)
}
