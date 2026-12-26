package tui

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"git.buetow.org/outside/internal/config"
	"git.buetow.org/outside/internal/places"
	"git.buetow.org/outside/internal/themes"
	"git.buetow.org/outside/internal/weather"
)

func (m *Model) key(msg tea.KeyMsg) tea.Cmd {
	if msg.String() == "ctrl+c" {
		m.quit = true
		return tea.Quit
	}
	m.message = ""
	switch m.mode {
	case modeSearch:
		return m.searchKey(msg)
	case modeCommand:
		return m.commandKey(msg)
	}
	// Several keys typed fast can arrive as one message.
	if msg.Type == tea.KeyRunes && len(msg.Runes) > 1 {
		cmds := []tea.Cmd{}
		for _, r := range msg.Runes {
			cmds = append(cmds, m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}))
		}
		return tea.Batch(cmds...)
	}
	switch m.mode {
	case modePlaces:
		return m.placesKey(msg.String())
	case modeDevices:
		return m.devicesKey(msg.String())
	case modeTheme:
		return m.themeKey(msg.String())
	case modeHelp:
		m.helpKey(msg.String())
		return nil
	}
	return m.viewKey(msg.String())
}

// digits collects a count before a command. A 0 without one is a
// command of its own.
func (m *Model) digits(key string) bool {
	if len(key) == 1 && key[0] >= '0' && key[0] <= '9' && (key != "0" || m.count != "") && len(m.count) < 4 {
		m.count += key
		return true
	}
	return false
}

// times takes the count; without one it is 1.
func (m *Model) times() int {
	n, err := strconv.Atoi(m.count)
	m.count = ""
	if err != nil || n < 1 {
		return 1
	}
	return n
}

// chord joins the two keys of gg, gt, gT and dd. Something else after
// the first key is taken as itself.
func (m *Model) chord(key string, firsts string) (string, bool) {
	if m.prefix != "" {
		both := m.prefix + key
		m.prefix = ""
		return both, true
	}
	if len(key) == 1 && strings.Contains(firsts, key) {
		m.prefix = key
		return "", false
	}
	return key, true
}

func (m *Model) viewKey(key string) tea.Cmd {
	if key == "esc" {
		if m.count == "" && m.prefix == "" {
			m.panel, m.scroll = panelDays, 0
		}
		m.count, m.prefix = "", ""
		return nil
	}
	if m.prefix == "" && m.digits(key) {
		return nil
	}
	key, whole := m.chord(key, "g")
	if !whole {
		return nil
	}
	counted := m.count != ""
	n := m.times()
	if m.moveKey(key, n, counted) {
		return nil
	}
	switch key {
	case "gt", "tab", "L":
		if counted && key == "gt" {
			return m.show(min(n, len(m.places)) - 1) // vim's 3gt: the third
		}
		return m.show(m.at + n)
	case "gT", "shift+tab", "H":
		return m.show(m.at - n)
	case "enter", "o":
		m.toggle(panelHour)
	case "a":
		m.toggle(panelAir)
	case "M":
		return m.openDevices()
	case "W":
		m.toggle(panelAlerts)
	case "r":
		return tea.Batch(m.load(true), m.sync(false))
	case "y":
		return m.yank()
	case "p":
		m.mode, m.list = modePlaces, m.at
		return m.loadAll()
	case "/":
		m.openSearch()
	case ":":
		m.mode, m.input, m.caret = modeCommand, nil, 0
	case "T":
		m.openThemes()
	case "?":
		m.mode, m.scroll = modeHelp, 0
	case "q", "ZZ":
		m.quit = true
		return tea.Quit
	}
	return nil
}

// moveKey is a step in time. False: the key is none.
func (m *Model) moveKey(key string, n int, counted bool) bool {
	switch key {
	case "l", "right":
		m.toHour(m.hour + n)
	case "h", "left":
		m.toHour(m.hour - n)
	case "w":
		m.toHour(m.hour + 6*n)
	case "b":
		m.toHour(m.hour - 6*n)
	case "j", "down":
		m.down(n)
	case "k", "up":
		m.down(-n)
	case "0", "^", "home":
		m.dayEdge(false)
	case "$", "end":
		m.dayEdge(true)
	case "gg", "n":
		m.toHour(0)
	case "G":
		m.lastDay(counted, n)
	default:
		return false
	}
	return true
}

func (m *Model) toggle(p panel) {
	m.scroll = 0
	if m.panel == p {
		m.panel = panelDays
		return
	}
	m.panel = p
}

// toHour moves the cursor; the past is not shown.
func (m *Model) toHour(i int) {
	if r := m.now().report; r != nil {
		m.hour = min(max(i, r.NowIndex), len(r.Hours)-1)
	}
}

// down is a day on, or a line in a panel that reads like a text.
func (m *Model) down(n int) {
	if m.panel == panelAir || m.panel == panelAlerts {
		m.scroll = max(0, m.scroll+n)
		return
	}
	r := m.now().report
	if r == nil {
		return
	}
	m.toHour(m.hour + 24*n)
}

// dayEdge goes to the first or the last hour of the cursor's day.
func (m *Model) dayEdge(end bool) {
	r := m.now().report
	if r == nil {
		return
	}
	day := m.dayOf(r, m.hour)
	step := -1
	if end {
		step = 1
	}
	i := m.hour
	for i+step >= r.NowIndex && i+step < len(r.Hours) && m.dayOf(r, i+step) == day {
		i += step
	}
	m.toHour(i)
}

// lastDay is G; with a count it is that day.
func (m *Model) lastDay(counted bool, n int) {
	r := m.now().report
	if r == nil {
		return
	}
	day := len(r.Days) - 1
	if counted {
		day = min(n, len(r.Days)) - 1
	}
	for i := range r.Hours {
		// Noon says more about a day than its midnight.
		if m.dayOf(r, i) == day && m.local(r, r.Hours[i].Time).Hour() == 12 {
			m.toHour(i)
			return
		}
	}
	m.toHour(len(r.Hours) - 1)
}

func (m *Model) local(r *weather.Report, unix int64) time.Time {
	loc, err := time.LoadLocation(r.Zone)
	if err != nil {
		loc = time.Local
	}
	return time.Unix(unix, 0).In(loc)
}

// dayOf is the index of the day an hour belongs to.
func (m *Model) dayOf(r *weather.Report, hour int) int {
	if hour >= len(r.Hours) {
		return 0
	}
	date := m.local(r, r.Hours[hour].Time).Format("2006-01-02")
	for i, d := range r.Days {
		if d.Date == date {
			return i
		}
	}
	return len(r.Days) - 1
}

func (m *Model) wheel(msg tea.MouseMsg) tea.Cmd {
	step := map[tea.MouseButton]int{tea.MouseButtonWheelDown: 1, tea.MouseButtonWheelUp: -1}[msg.Button]
	switch {
	case step == 0:
	case m.mode == modeHelp || m.panel == panelAir || m.panel == panelAlerts:
		m.scroll = max(0, m.scroll+step)
	case m.mode == modeView:
		m.toHour(m.hour + step)
	}
	return nil
}

// yank copies the page in a line, through the terminal (OSC 52), which
// also works over ssh.
func (m *Model) yank() tea.Cmd {
	p, ok := m.place()
	r := m.now().report
	if !ok || r == nil {
		return nil
	}
	m.say("Copied: " + Line(p, r))
	return copyText(Line(p, r))
}

// Line is a place in one line, for a status bar or a message.
func Line(p places.Place, r *weather.Report) string {
	parts := []string{fmt.Sprintf("%s %.0f%s %s", p.Name, r.Current.Temp, r.Units.Temp, r.Current.Text), r.Headline}
	if r.Air != nil {
		parts = append(parts, fmt.Sprintf("air %s (%.0f)", strings.ToLower(r.Air.Text), r.Air.Index))
	}
	return strings.Join(parts, " · ")
}

// --- the list of places ---

func (m *Model) loadAll() tea.Cmd {
	cmds := []tea.Cmd{}
	for _, p := range m.places[:min(len(m.places), 30)] {
		cmds = append(cmds, m.loadPlace(p, false))
	}
	return tea.Batch(cmds...)
}

func (m *Model) placesKey(key string) tea.Cmd {
	if m.prefix == "" && m.digits(key) {
		return nil
	}
	key, whole := m.chord(key, "gd")
	if !whole {
		return nil
	}
	n := m.times()
	last := len(m.places) - 1
	switch key {
	case "j", "down":
		m.list = min(m.list+n, max(0, last))
	case "k", "up":
		m.list = max(m.list-n, 0)
	case "gg":
		m.list = 0
	case "G":
		m.list = max(0, last)
	case "J":
		return m.movePlace(min(m.list+n, last))
	case "K":
		return m.movePlace(max(m.list-n, 0))
	case "dd", "x":
		return m.removePlace()
	case "u":
		return m.undo()
	case "R":
		return m.openRename()
	case "/", "a", "i":
		m.openSearch()
	case "enter", "l", "o":
		m.mode = modeView
		return m.show(m.list)
	case ":":
		m.mode, m.input, m.caret = modeCommand, nil, 0
	case "?":
		m.mode, m.scroll = modeHelp, 0
	case "esc", "q", "p", "h":
		m.mode = modeView
		return m.show(m.at)
	}
	return nil
}

func (m *Model) movePlace(to int) tea.Cmd {
	from := m.list
	if from == to || len(m.places) == 0 {
		return nil
	}
	cmd := m.edit(func(l *places.List, now time.Time) { l.Move(from, to, now) })
	m.list = to
	return cmd
}

// openRename puts the name of the place under the cursor on the command
// line, to be changed there.
func (m *Model) openRename() tea.Cmd {
	if m.list >= len(m.places) {
		return nil
	}
	cmd := m.show(m.list) // the command is about the place shown
	m.mode, m.input = modeCommand, []rune("name "+m.places[m.list].Name)
	m.caret = len(m.input)
	return cmd
}

// rename gives the place shown a name of one's own.
func (m *Model) rename(name string) tea.Cmd {
	p, ok := m.place()
	if !ok || places.CleanName(name) == "" {
		m.fail("Which name? For example :name Home")
		return nil
	}
	cmd := m.edit(func(l *places.List, now time.Time) { l.Rename(p.ID, name, now) })
	m.say(p.Name + " is now " + places.CleanName(name))
	return cmd
}

func (m *Model) removePlace() tea.Cmd {
	if m.list >= len(m.places) {
		return nil
	}
	p := m.places[m.list]
	m.removed = append(m.removed, p)
	cmd := m.edit(func(l *places.List, now time.Time) { l.Remove(p.ID, now) })
	m.say(p.Name + " removed; u brings it back")
	return cmd
}

func (m *Model) undo() tea.Cmd {
	if len(m.removed) == 0 {
		m.say("Nothing to undo")
		return nil
	}
	p := m.removed[len(m.removed)-1]
	m.removed = m.removed[:len(m.removed)-1]
	return m.edit(func(l *places.List, now time.Time) { l.Put(p, now) })
}

// --- typing: the search and the command line ---

func (m *Model) query() string { return strings.TrimSpace(string(m.input)) }

// typeKey edits the input line; it is false for a key that is not
// editing.
func (m *Model) typeKey(msg tea.KeyMsg) bool {
	switch msg.String() {
	case "left", "ctrl+b":
		m.caret = max(0, m.caret-1)
	case "right", "ctrl+f":
		m.caret = min(len(m.input), m.caret+1)
	case "home", "ctrl+a":
		m.caret = 0
	case "end", "ctrl+e":
		m.caret = len(m.input)
	case "backspace", "ctrl+h":
		if m.caret > 0 {
			m.input = slices.Delete(m.input, m.caret-1, m.caret)
			m.caret--
		}
	case "delete":
		if m.caret < len(m.input) {
			m.input = slices.Delete(m.input, m.caret, m.caret+1)
		}
	case "ctrl+u":
		m.input, m.caret = m.input[m.caret:], 0
	case "ctrl+w":
		i := m.caret
		for i > 0 && m.input[i-1] == ' ' {
			i--
		}
		for i > 0 && m.input[i-1] != ' ' {
			i--
		}
		m.input, m.caret = slices.Delete(m.input, i, m.caret), i
	default:
		if (msg.Type != tea.KeyRunes && msg.Type != tea.KeySpace) || msg.Alt {
			return false
		}
		clean := []rune{}
		for _, r := range msg.Runes {
			if r >= ' ' && r != 0x7f {
				clean = append(clean, r)
			}
		}
		if len(m.input)+len(clean) <= 200 {
			m.input = slices.Insert(m.input, m.caret, clean...)
			m.caret += len(clean)
		}
	}
	return true
}

func (m *Model) openSearch() {
	m.mode, m.input, m.caret, m.found, m.asked, m.streets, m.pick = modeSearch, nil, 0, nil, "", false, 0
}

func (m *Model) searchKey(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "esc":
		if len(m.places) == 0 {
			m.quit = true
			return tea.Quit
		}
		m.mode = modeView
		return m.load(false)
	case "enter":
		if m.query() != "" && m.asked != m.query() {
			return m.searchNow(m.query()) // do not take a result of an older query
		}
		return m.choose()
	case "ctrl+o":
		return m.searchStreets()
	case "down", "ctrl+n", "ctrl+j", "tab":
		m.pick = min(m.pick+1, max(0, len(m.found)-1))
		return nil
	case "up", "ctrl+p", "ctrl+k", "shift+tab":
		m.pick = max(m.pick-1, 0)
		return nil
	}
	before := m.query()
	if !m.typeKey(msg) || m.query() == before {
		return nil
	}
	query := m.query()
	return tea.Tick(250*time.Millisecond, func(time.Time) tea.Msg { return searchMsg{query} })
}

// searchNow asks, unless more has been typed since.
func (m *Model) searchNow(query string) tea.Cmd {
	if m.mode != modeSearch || query != m.query() || query == m.asked {
		return nil
	}
	if len([]rune(query)) < 2 {
		m.found = nil
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		found, err := m.app.Search(ctx, query)
		return foundMsg{query, found, false, err}
	}
}

// searchStreets looks for the query as an address. Only on its own key:
// see weather.Client.Addresses.
func (m *Model) searchStreets() tea.Cmd {
	query := m.query()
	if len([]rune(query)) < 3 {
		m.say("Type a street, a district or an address first")
		return nil
	}
	m.say("Asking OpenStreetMap…")
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		found, err := m.app.Addresses(ctx, query)
		return foundMsg{query, found, true, err}
	}
}

func (m *Model) choose() tea.Cmd {
	if m.pick >= len(m.found) {
		return nil
	}
	f := m.found[m.pick]
	return m.addPlace(places.New(f.Name, f.Region, f.Country, f.Lat, f.Lon))
}

func (m *Model) addPlace(p places.Place) tea.Cmd {
	full := false
	cmd := m.edit(func(l *places.List, now time.Time) {
		if there, ok := l.At(p.ID); ok && there.Name != p.Name {
			m.say(places.Same(p, there))
		}
		full = !l.Add(p, now)
	})
	if full {
		m.fail(fmt.Sprintf("%d places are enough", places.Max))
	}
	m.mode = modeView
	for i, q := range m.places {
		if q.ID == p.ID {
			return tea.Batch(cmd, m.show(i))
		}
	}
	return cmd
}

// --- themes ---

func (m *Model) openThemes() {
	m.mode, m.was = modeTheme, m.app.Config.Get("theme")
	m.list = max(0, slices.Index(themes.Names(), m.was))
}

func (m *Model) themeKey(key string) tea.Cmd {
	names := themes.Names()
	if m.prefix == "" && m.digits(key) {
		return nil
	}
	key, whole := m.chord(key, "g")
	if !whole {
		return nil
	}
	n := m.times()
	switch key {
	case "j", "down":
		m.list = min(m.list+n, len(names)-1)
	case "k", "up":
		m.list = max(m.list-n, 0)
	case "gg":
		m.list = 0
	case "G":
		m.list = len(names) - 1
	case "enter", "l", "o":
		m.mode = modeView
		m.set("theme", names[m.list])
		return nil
	case "esc", "q", "h", "T":
		m.mode = modeView
		m.setTheme(m.was)
		return nil
	}
	m.setTheme(names[m.list]) // seen before it is chosen
	return nil
}

func (m *Model) helpKey(key string) {
	switch key {
	case "j", "down":
		m.scroll++
	case "k", "up":
		m.scroll = max(0, m.scroll-1)
	case "ctrl+d", "pgdown", " ":
		m.scroll += m.h / 2
	case "ctrl+u", "pgup":
		m.scroll = max(0, m.scroll-m.h/2)
	case "g":
		m.scroll = 0
	case "G":
		m.scroll = 1000 // the view stops at the end
	default:
		m.mode, m.scroll = modeView, 0
	}
}

// --- the command line ---

// commands are what can be typed after a colon, with their arguments.
var commands = []struct {
	name, args, about string
	values            []string
}{
	{"add", "NAME", "add a place", nil},
	{"rm", "[NAME]", "remove this place, or that one", nil},
	{"name", "NAME", "call this place as you like", nil},
	{"theme", "[NAME]", "the colours", config.Choices["theme"]},
	{"units", "", "metric, metric-ms, uk or us", config.Choices["units"]},
	{"air", "", "the air index: auto, eu or us", config.Choices["air_index"]},
	{"source", "", "where the air is from: a model, or devices that measure", config.Choices["air_source"]},
	{"pick", "", "of the devices nearby take the median or the nearest", config.Choices["air_pick"]},
	{"devices", "", "those that measure the air around here", nil},
	{"model", "", "the weather model", config.Choices["weather_model"]},
	{"sensitive", "", "advice for asthma, heart or lung disease: yes or no", []string{"yes", "no"}},
	{"server", "[URL]", "keep the places in step with a server; off forgets it", []string{"off"}},
	{"sync", "", "do that now", nil},
	{"refresh", "", "ask for the forecast again", nil},
	{"help", "", "all keys", nil},
	{"quit", "", "leave", nil},
}

func (m *Model) commandKey(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "esc":
		m.mode = modeView
		return nil
	case "enter":
		m.mode = modeView
		return m.command(m.query())
	case "tab":
		m.complete()
		return nil
	case "backspace", "ctrl+h":
		if len(m.input) == 0 {
			m.mode = modeView // as in vi
			return nil
		}
	}
	m.typeKey(msg)
	return nil
}

// suggestions are the ways the typed command can go on.
func (m *Model) suggestions() []string {
	text := string(m.input)
	name, arg, hasArg := strings.Cut(text, " ")
	out := []string{}
	for _, c := range commands {
		if !hasArg && strings.HasPrefix(c.name, name) {
			out = append(out, c.name)
		}
		if hasArg && c.name == name {
			for _, v := range c.values {
				if strings.HasPrefix(v, arg) {
					out = append(out, name+" "+v)
				}
			}
		}
	}
	return out
}

func (m *Model) complete() {
	s := m.suggestions()
	if len(s) == 0 {
		return
	}
	common := s[0]
	for _, t := range s[1:] {
		for !strings.HasPrefix(t, common) {
			common = common[:len(common)-1]
		}
	}
	if len(s) == 1 && !strings.Contains(common, " ") {
		common += " "
	}
	if len(common) > len(string(m.input)) {
		m.input = []rune(common)
	}
	m.caret = len(m.input)
}

func (m *Model) command(line string) tea.Cmd {
	name, arg, _ := strings.Cut(line, " ")
	arg = strings.TrimSpace(arg)
	if n, err := strconv.Atoi(name); err == nil && n > 0 {
		return m.show(min(n, len(m.places)) - 1)
	}
	switch name {
	case "":
	case "q", "q!", "quit", "wq", "x", "qa":
		m.quit = true
		return tea.Quit
	case "h", "help":
		m.mode, m.scroll = modeHelp, 0
	case "add":
		m.openSearch()
		m.input = []rune(arg)
		m.caret = len(m.input)
		return m.searchNow(arg)
	case "rm":
		return m.rm(arg)
	case "name", "rename":
		return m.rename(arg)
	case "devices":
		return m.openDevices()
	case "server":
		return m.server(arg)
	case "sync":
		return m.sync(true)
	case "r", "refresh", "e", "e!":
		return m.load(true)
	default:
		return m.setting(name, arg)
	}
	return nil
}

// setting is a command that changes one.
func (m *Model) setting(name, arg string) tea.Cmd {
	switch name {
	case "theme", "colo", "colorscheme":
		if arg == "" {
			m.openThemes()
			return nil
		}
		m.set("theme", arg)
	case "units":
		m.set("units", arg)
	case "air":
		m.set("air_index", arg)
	case "source":
		return m.setSource("air_source", arg)
	case "pick":
		m.set("air_pick", arg)
	case "model":
		return m.setSource("weather_model", arg)
	case "sensitive":
		m.set("sensitive", arg)
	default:
		m.fail("There is no command " + name + "; ? lists them")
	}
	return nil
}

func (m *Model) rm(name string) tea.Cmd {
	p, ok := m.place()
	if name != "" {
		p, ok = m.app.Find(name)
	}
	if !ok {
		m.fail("There is no such place")
		return nil
	}
	for i, q := range m.places {
		if q.ID == p.ID {
			m.list = i
		}
	}
	cmd := m.removePlace()
	m.say(p.Name + " removed; p then u brings it back")
	if len(m.places) == 0 {
		m.openSearch()
		return cmd
	}
	return tea.Batch(cmd, m.load(false))
}

// set changes a setting; everything on the screen follows.
func (m *Model) set(key, value string) {
	if err := m.app.Config.Set(key, value); err != nil {
		m.fail(err.Error())
		return
	}
	m.setTheme(m.app.Config.Get("theme"))
	m.buildAll()
	m.say(strings.ReplaceAll(key, "_", " ") + ": " + value)
}

// setSource is a setting for which the services have to be asked anew.
func (m *Model) setSource(key, value string) tea.Cmd {
	m.set(key, value)
	if m.failed {
		return nil
	}
	return m.load(false)
}

func (m *Model) server(address string) tea.Cmd {
	switch address {
	case "":
		if m.app.HasServer() {
			m.say(m.app.Config.Get("server") + " · " + m.synced)
			return nil
		}
		m.say("No server. Everything works without; :server URL keeps the places in step")
		return nil
	case "off":
		address = ""
	}
	if err := m.app.Config.Set("server", address); err != nil {
		m.fail(err.Error())
		return nil
	}
	m.synced = ""
	if address == "" {
		m.say("The server is forgotten; the places stay")
		return nil
	}
	if p, _ := m.app.Config.Password(); p == "" {
		m.fail("Now its password: leave and run: outside login")
		return nil
	}
	return m.sync(true)
}
