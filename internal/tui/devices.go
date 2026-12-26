package tui

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"git.buetow.org/outside/internal/places"
	"git.buetow.org/outside/internal/weather"
)

// The devices that measure the air around the place shown: a list, and
// beside it where they are.

type devicesMsg struct {
	id    string // of the place
	found []weather.Reading
	err   error
}

func (m *Model) openDevices() tea.Cmd {
	p, ok := m.place()
	if !ok {
		return nil
	}
	m.mode, m.list, m.devices, m.asking = modeDevices, 0, nil, true
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		found, err := m.app.Devices(ctx, p)
		return devicesMsg{p.ID, found, err}
	}
}

func (m *Model) devicesFound(msg devicesMsg) {
	p, _ := m.place()
	if m.mode != modeDevices || msg.id != p.ID {
		return
	}
	m.devices, m.asking = msg.found, false
	if msg.err != nil {
		m.fail(strings.ReplaceAll(msg.err.Error(), "\n", "; "))
	}
	for i, d := range m.devices {
		if d.ID == m.app.Sources(p).Station {
			m.list = i
		}
	}
}

func (m *Model) devicesKey(key string) tea.Cmd {
	if m.prefix == "" && m.digits(key) {
		return nil
	}
	key, whole := m.chord(key, "g")
	if !whole {
		return nil
	}
	n, last := m.times(), max(0, len(m.devices)-1)
	switch key {
	case "j", "down":
		m.list = min(m.list+n, last)
	case "k", "up":
		m.list = max(m.list-n, 0)
	case "gg":
		m.list = 0
	case "G":
		m.list = last
	case "enter", "o":
		return m.pin()
	case "x":
		return m.unpin()
	case "?":
		m.mode, m.scroll = modeHelp, 0
	case "esc", "q", "M", "h":
		m.mode = modeView
	}
	return nil
}

// pin takes the air of the place from the device under the cursor.
func (m *Model) pin() tea.Cmd {
	p, ok := m.place()
	if !ok || m.list >= len(m.devices) {
		return nil
	}
	d := m.devices[m.list]
	return m.pinned(p, d.ID, d.Name+" now stands for the air of "+p.Name+"; x in this list undoes it")
}

func (m *Model) unpin() tea.Cmd {
	p, _ := m.place()
	return m.pinned(p, "", "The air of "+p.Name+" is from the source of the settings again")
}

func (m *Model) pinned(p places.Place, station, said string) tea.Cmd {
	if err := m.app.Pin(p, station); err != nil {
		m.fail(err.Error())
		return nil
	}
	m.mode, m.panel, m.scroll = modeView, panelAir, 0
	m.say(said)
	return m.load(false) // what is kept is from other sources
}

func (m *Model) devicesView(w int) []string {
	p := m.paint
	place, _ := m.place()
	out := []string{m.heading("What measures the air around " + place.Name), ""}
	if len(m.devices) == 0 {
		text := "Asking for the devices…"
		if !m.asking {
			text = "No device reports from around here."
		}
		return append(out, p.muted("  "+text))
	}
	room := max(1, m.h-6)
	from := window(m.list, len(m.devices), room)
	plot := []string{}
	const list = 62
	if w >= list+24 {
		plot = m.plot(place, w-list-2, room)
	}
	pinned := m.app.Sources(place).Station
	for i := from; i < min(len(m.devices), from+room); i++ {
		line := p.fit(m.deviceLine(place, m.devices[i], i == m.list, m.devices[i].ID == pinned), min(w, list))
		if i-from < len(plot) {
			line += plot[i-from]
		}
		out = append(out, line)
	}
	for i := len(m.devices) - from; i < len(plot); i++ { // the map can be higher than the list
		out = append(out, p.fit("", list)+plot[i])
	}
	return append(out, "", p.muted("  Sensor.Community, World Air Quality Index. + is "+place.Name+"."))
}

func (m *Model) deviceLine(place places.Place, d weather.Reading, cursor, pinned bool) string {
	p := m.paint
	name := p.text("  " + d.Name)
	if cursor {
		name = p.text(" ") + p.picked().Render(" "+d.Name+" ")
	}
	mark := "  "
	if pinned {
		mark = "✓ "
	}
	index := ""
	if d.Index != nil {
		index = p.on(d.Band).Render(fmt.Sprintf("● %.0f", *d.Index))
		if d.Scale == "us" {
			index += p.muted(" US")
		}
	}
	fine := ""
	if v, ok := d.Values["pm2_5"]; ok {
		fine = fmt.Sprintf("PM2.5 %s", amountOf(v))
	}
	return p.fit(name, 25) + p.accent(mark) + p.fit(p.muted(fmt.Sprintf("%.1f km %s", d.Km, d.Direction(place.Lat, place.Lon))), 11) + p.fit(index, 10) + p.muted(fine)
}

// plot is where the devices are, north up, the place in the middle. A
// cell of a terminal is about twice as high as it is wide.
func (m *Model) plot(place places.Place, w, h int) []string {
	p := m.paint
	cells := make([][]string, h)
	for y := range cells {
		cells[y] = make([]string, w)
		for x := range cells[y] {
			cells[y][x] = p.text(" ")
		}
	}
	far := 1.0
	for _, d := range m.devices {
		far = math.Max(far, d.Km)
	}
	scale := math.Min(float64(w-1)/4, float64(h-1)/2) / far // rows a km
	put := func(lat, lon float64, sign string) {
		north, east := (lat-place.Lat)*111.2, (lon-place.Lon)*111.2*math.Cos(place.Lat*math.Pi/180)
		y, x := h/2-int(math.Round(north*scale)), w/2+int(math.Round(2*east*scale))
		if y >= 0 && y < h && x >= 0 && x < w {
			cells[y][x] = sign
		}
	}
	for i := len(m.devices) - 1; i >= 0; i-- { // the nearest on top
		d := m.devices[i]
		color := d.Band
		if color == "" {
			color = "muted"
		}
		put(d.Lat, d.Lon, p.on(color).Render("●"))
	}
	put(place.Lat, place.Lon, p.accent("+"))
	if m.list < len(m.devices) {
		put(m.devices[m.list].Lat, m.devices[m.list].Lon, p.picked().Render("●"))
	}
	lines := make([]string, h)
	for y := range cells {
		lines[y] = strings.Join(cells[y], "")
	}
	return lines
}
