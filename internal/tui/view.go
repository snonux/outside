package tui

import (
	"fmt"
	"math"
	"strings"

	"git.buetow.org/outside/internal/themes"
	"git.buetow.org/outside/internal/weather"
)

const maxWidth = 120 // lines longer than this are hard to follow

// View draws the screen: always exactly h lines of w cells, so that
// nothing of an earlier picture stays.
func (m *Model) View() string {
	if m.quit {
		return ""
	}
	w := min(m.w, maxWidth)
	var body []string
	switch m.mode {
	case modePlaces:
		body = m.placesView(w)
	case modeSearch:
		body = m.searchView(w)
	case modeTheme:
		body = m.themeView(w)
	case modeHelp:
		body = m.helpView(w)
	case modeDevices:
		body = m.devicesView(w)
	default:
		body = m.pageView(w)
	}
	lines := make([]string, 0, m.h)
	for i := 0; i < m.h-1; i++ {
		line := ""
		if i < len(body) {
			line = body[i]
		}
		lines = append(lines, m.paint.fit(line, m.w))
	}
	lines = append(lines, m.paint.fit(m.footer(w), m.w))
	return strings.Join(lines, "\n")
}

// footer is the command line, a message, or the few keys to start with.
func (m *Model) footer(w int) string {
	p := m.paint
	switch {
	case m.mode == modeCommand:
		line := p.accent(" :") + m.inputLine()
		if s := m.suggestions(); len(s) > 0 && len(m.input) > 0 {
			line += p.muted("   " + strings.Join(s[:min(len(s), 6)], "  "))
		}
		return line
	case m.message != "" && m.failed:
		return p.on("danger").Render(" " + m.message)
	case m.message != "":
		return p.text(" " + m.message)
	case m.count+m.prefix != "":
		return p.muted(" " + m.count + m.prefix)
	}
	keys := " h l hour   j k day   tab place   enter more   a air   / find   ? help"
	switch m.mode {
	case modePlaces:
		keys = " j k move   enter show   / add   dd remove   R rename   u undo   J K sort   esc"
	case modeSearch:
		keys = " type a name, or 42.70, 23.32   enter take   ^o addresses   esc back"
	case modeTheme:
		keys = " j k try   enter keep   esc back"
	case modeDevices:
		keys = " j k move   enter take the air from it   x from the settings again   esc back"
	case modeHelp:
		keys = " j k scroll   any other key back"
	}
	left := p.muted(keys)
	right := p.muted(m.status() + " ")
	if room := w - width(left) - width(right); room > 1 {
		return left + p.on("text").Render(strings.Repeat(" ", room)) + right
	}
	return left
}

// status is how old the forecast is, and what the server does.
func (m *Model) status() string {
	f := m.now()
	parts := []string{}
	if m.mode == modeView && m.app.HasServer() && strings.HasPrefix(m.synced, "not") {
		parts = append(parts, "offline from server")
	}
	switch {
	case f.loading && f.report == nil:
	case f.loading:
		parts = append(parts, "updating…")
	case f.report != nil:
		parts = append(parts, "Open-Meteo, "+age(f.report.Now-f.report.Fetched))
	}
	return strings.Join(parts, " · ")
}

func age(seconds int64) string {
	switch {
	case seconds < 90:
		return "just now"
	case seconds < 3600:
		return fmt.Sprintf("%d min ago", seconds/60)
	case seconds < 48*3600:
		return fmt.Sprintf("%d h ago", seconds/3600)
	}
	return fmt.Sprintf("%d days ago", seconds/86400)
}

func (m *Model) inputLine() string {
	p := m.paint
	at := " "
	rest := ""
	if m.caret < len(m.input) {
		at, rest = string(m.input[m.caret]), string(m.input[m.caret+1:])
	}
	return p.text(string(m.input[:m.caret])) + p.picked().Render(at) + p.text(rest)
}

// --- the page of a place ---

func (m *Model) pageView(w int) []string {
	f := m.now()
	out := []string{m.tabs(w), ""}
	r := f.report
	if r == nil {
		switch {
		case f.loading:
			out = append(out, m.paint.muted("  Asking for the forecast…"))
		case f.err != "":
			out = append(out, m.paint.on("danger").Render("  "+upper(f.err)), m.paint.muted("  r tries again"))
		}
		return out
	}
	out = append(out, m.alertLine(r)...)
	if f.err != "" {
		out = append(out, m.paint.on("moderate").Render("  "+upper(f.err)+". This is from "+age(r.Now-r.Fetched)+"."), "")
	}
	out = append(out, m.nowView(r, w)...)
	out = append(out, "")
	out = append(out, m.hoursView(r, w)...)
	out = append(out, "")
	rest := m.h - 1 - len(out)
	switch m.panel {
	case panelHour:
		out = append(out, m.hourPanel(r, w)...)
	case panelAir:
		out = append(out, m.scrolled(m.airPanel(r, w), rest)...)
	case panelAlerts:
		out = append(out, m.scrolled(m.alertPanel(r, w), rest)...)
	default:
		out = append(out, m.daysView(r, w, rest)...)
	}
	return out
}

func upper(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// scrolled is the part of a panel that fits.
func (m *Model) scrolled(lines []string, room int) []string {
	room = max(room, 1)
	m.scroll = min(m.scroll, max(0, len(lines)-room))
	out := lines[m.scroll:]
	if len(out) > room {
		out = append(append([]string{}, out[:room-1]...), m.paint.muted("  ↓ j"))
	}
	return out
}

// tabs are the places in a row, moved along so that this one is seen.
func (m *Model) tabs(w int) string {
	p := m.paint
	from := 0
	for {
		line := p.text(" ")
		seen := false
		for i := from; i < len(m.places); i++ {
			name := " " + m.places[i].Name + " "
			if i == m.at {
				line += p.picked().Render(name)
				seen = width(line) <= w
			} else {
				line += p.muted(name)
			}
		}
		if seen || from >= m.at {
			return p.fit(line, w)
		}
		from++
	}
}

func (m *Model) alertLine(r *weather.Report) []string {
	if len(r.Alerts) == 0 {
		return nil
	}
	a := r.Alerts[0]
	text := "  ⚠ " + a.Title + m.alertTime(r, a)
	if n := len(r.Alerts); n > 1 {
		text += fmt.Sprintf(", and %d more", n-1)
	}
	return []string{m.paint.on(alertColor(a)).Bold(true).Render(text) + m.paint.muted("   W reads it"), ""}
}

func alertColor(a weather.Alert) string {
	return map[string]string{"minor": "moderate", "moderate": "moderate", "severe": "poor", "extreme": "danger"}[a.Severity]
}

func (m *Model) alertTime(r *weather.Report, a weather.Alert) string {
	out := ""
	if a.From > r.Now {
		out = ", from " + m.stamp(r, a.From)
	}
	if a.To > 0 {
		out += ", until " + m.stamp(r, a.To)
	}
	return out
}

// stamp is a time, with its day when that is not today.
func (m *Model) stamp(r *weather.Report, unix int64) string {
	t := m.local(r, unix)
	if t.Format("2006-01-02") == m.local(r, r.Now).Format("2006-01-02") {
		return m.clock(r, unix)
	}
	return t.Format("Mon ") + m.clock(r, unix)
}

func (m *Model) clock(r *weather.Report, unix int64) string {
	if r.Clock == 12 {
		return m.local(r, unix).Format("3:04 pm")
	}
	return m.local(r, unix).Format("15:04")
}

// celsius is for the colours only.
func celsius(r *weather.Report, t float64) float64 {
	if r.Units.Temp == "°F" {
		return (t - 32) * 5 / 9
	}
	return t
}

func (m *Model) degrees(r *weather.Report, t float64) string {
	return m.paint.on(m.paint.warmth(celsius(r, t))).Bold(true).Render(fmt.Sprintf("%.0f°", t))
}

// nowView is the present: the temperature and what to know, side by side.
func (m *Model) nowView(r *weather.Report, w int) []string {
	p := m.paint
	c := r.Current
	left := []string{
		p.text("  ") + p.icon(c.Icon, c.Day).Render(glyph(c.Icon, c.Day)) + p.text(" ") + m.degrees(r, c.Temp) + p.bold(" "+c.Text),
		p.muted("    feels ") + p.text(fmt.Sprintf("%.0f°", c.Feels)),
		p.muted("    wind  ") + p.text(fmt.Sprintf("%.0f %s %s", c.Wind, r.Units.Wind, c.Compass)),
	}
	if len(r.Days) > 0 {
		left[1] += p.muted("   high ") + p.text(fmt.Sprintf("%.0f°", r.Days[0].Max)) + p.muted("   low ") + p.text(fmt.Sprintf("%.0f°", r.Days[0].Min))
		if len(r.Days[0].UVText) > 0 && r.Days[0].UV >= 3 {
			left[2] += p.muted("   UV ") + p.on(r.Days[0].UVBand).Render(fmt.Sprintf("%.0f %s", r.Days[0].UV, strings.ToLower(r.Days[0].UVText)))
		}
	}
	if r.Yesterday != "" {
		left = append(left, p.muted("    "+r.Yesterday))
	}
	right := []string{p.bold(r.Headline)}
	if r.Soon.Text != "" {
		right[0] = p.on("rain").Bold(true).Render(r.Soon.Text) + p.muted("  ") + p.text(r.Headline)
	}
	if r.Best.Text != "" {
		right = append(right, p.muted("Best outside  ")+p.text(r.Best.Text))
	}
	right = append(right, m.airLine(r))
	if s := m.pollenLine(r); s != "" {
		right = append(right, s)
	}
	if w < 84 {
		out := left
		for _, line := range right {
			out = append(out, p.text("    ")+line)
		}
		return out
	}
	out := []string{}
	for i := 0; i < max(len(left), len(right)); i++ {
		a, b := "", ""
		if i < len(left) {
			a = left[i]
		}
		if i < len(right) {
			b = right[i]
		}
		out = append(out, p.fit(a, 42)+b)
	}
	return out
}

func (m *Model) airLine(r *weather.Report) string {
	p := m.paint
	if r.Air == nil {
		return p.muted("Air           no data")
	}
	line := p.muted("Air           ") + p.on(r.Air.Band).Bold(true).Render(fmt.Sprintf("● %s %.0f", r.Air.Text, r.Air.Index))
	if r.Air.Main != "" {
		line += p.muted(", mostly " + r.Air.Main)
	}
	return line
}

// pollenLine names what is in the air in an amount worth naming.
func (m *Model) pollenLine(r *weather.Report) string {
	p := m.paint
	out := []string{}
	for _, x := range r.Pollen {
		if x.Level >= 1 {
			out = append(out, p.text(x.Label+" ")+p.on(x.Band).Render(strings.ToLower(x.Text)))
		}
	}
	if len(out) == 0 {
		return ""
	}
	return p.muted("Pollen        ") + strings.Join(out, p.muted(", "))
}

// hoursView is a strip of hours. It begins at the present and moves when
// the cursor leaves it.
func (m *Model) hoursView(r *weather.Report, w int) []string {
	p := m.paint
	const cell, label = 4, 8
	n := max(1, (w-label)/cell)
	from := r.NowIndex
	if m.hour-from >= n {
		from = m.hour - n + 1
	}
	rows := make([]string, 6)
	names := []string{"", "", "temp", "rain", "chance", "air"}
	for i := range rows {
		rows[i] = p.fit(p.muted("  "+names[i]), label)
	}
	most := 2.0 // mm; a drizzle should not look like a flood
	if r.Units.Rain == "in" {
		most = 0.08
	}
	for i := from; i < min(from+n, len(r.Hours)); i++ {
		most = math.Max(most, r.Hours[i].Rain)
	}
	anyRain := false
	for i := from; i < min(from+n, len(r.Hours)); i++ {
		h := r.Hours[i]
		t := m.local(r, h.Time)
		hour := t.Format("15")
		if r.Clock == 12 {
			hour = strings.TrimSuffix(t.Format("3pm"), "m")
		}
		style := p.on("muted")
		if t.Hour() == 0 {
			hour, style = t.Format("Mon"), p.on("accent")
		}
		cellOf := func(s string) string { return p.text(strings.Repeat(" ", max(0, cell-1-width(s)))) + s + p.text(" ") }
		if i == m.hour {
			rows[0] += p.picked().Render(fmt.Sprintf("%3s", hour)) + p.text(" ")
		} else {
			rows[0] += cellOf(style.Render(hour))
		}
		rows[1] += cellOf(p.icon(h.Icon, h.Day).Render(glyph(h.Icon, h.Day)))
		rows[2] += cellOf(m.degrees(r, h.Temp))
		rows[3] += cellOf(p.on("rain").Render(strings.Repeat(block(h.Rain/most), 2)))
		chance := ""
		if h.Prob >= 10 {
			chance = fmt.Sprintf("%.0f", h.Prob)
			anyRain = true
		}
		rows[4] += cellOf(p.on("rain").Render(chance))
		air := p.muted("·")
		if h.Air != nil {
			air = p.on(h.AirBand).Render(fmt.Sprintf("%.0f", *h.Air))
		}
		rows[5] += cellOf(air)
	}
	if !anyRain && m.h < 30 {
		rows = append(rows[:3], rows[5]) // nothing to see: give the room to the days
	}
	return rows
}

// daysView is one line a day, with the span of its temperatures on a
// scale that all days share.
func (m *Model) daysView(r *weather.Report, w, room int) []string {
	p := m.paint
	low, high := math.Inf(1), math.Inf(-1)
	for _, d := range r.Days {
		low, high = math.Min(low, d.Min), math.Max(high, d.Max)
	}
	here := m.dayOf(r, m.hour)
	bar := min(24, w-60)
	out := []string{}
	for i, d := range r.Days {
		name := d.Name
		if i > 1 {
			name = name[:3] + m.local(r, d.Time+3*3600).Format(" 2")
		}
		mark, style := "  ", p.on("text")
		if i == here {
			mark, style = "▸ ", p.on("accent").Bold(true)
		}
		line := style.Render(mark) + p.fit(style.Render(name), 10) + p.icon(d.Icon, true).Render(glyph(d.Icon, true)) + p.text(" ")
		if w >= 70 {
			line += p.fit(p.text(d.Text), 20)
		}
		wet := ""
		if d.Prob >= 10 {
			wet = fmt.Sprintf("%.0f%%", d.Prob)
			if amount := d.Rain; amount > 0 {
				wet += fmt.Sprintf(" %s %s", amountOf(amount), r.Units.Rain)
			}
		}
		line += p.fit(p.on("rain").Render(wet), 13) + p.text(strings.Repeat(" ", max(0, 4-len(fmt.Sprintf("%.0f°", d.Min))+1))) + m.degrees(r, d.Min) + p.text(" ")
		if bar >= 6 {
			line += m.span(r, d, low, high, bar) + p.text(" ")
		}
		line += p.fit(m.degrees(r, d.Max), 6)
		if d.Air != nil && w >= 70 {
			line += p.on(d.AirBand).Render("● " + d.AirText)
		}
		out = append(out, line)
	}
	if len(out) > room && room > 0 {
		// The cursor's day stays in sight.
		from := min(max(0, here-room+1), len(out)-room)
		out = out[from : from+room]
	}
	return out
}

func amountOf(v float64) string {
	if v >= 10 {
		return fmt.Sprintf("%.0f", v)
	}
	return strings.TrimSuffix(fmt.Sprintf("%.1f", v), ".0")
}

func (m *Model) span(r *weather.Report, d weather.Day, low, high float64, n int) string {
	p := m.paint
	scale := math.Max(high-low, 1)
	from := int(math.Round((d.Min - low) / scale * float64(n-1)))
	to := int(math.Round((d.Max - low) / scale * float64(n-1)))
	out := strings.Builder{}
	for i := 0; i < n; i++ {
		if i < from || i > to {
			out.WriteString(p.on("border").Render("─"))
			continue
		}
		t := low + scale*float64(i)/float64(n-1)
		out.WriteString(p.on(p.warmth(celsius(r, t))).Render("━"))
	}
	return out.String()
}

// --- the panels ---

func (m *Model) heading(s string) string { return m.paint.accent("  " + s) }

// pairs lays facts out in columns.
func (m *Model) pairs(facts [][2]string, w int) []string {
	p := m.paint
	const column = 30
	n := max(1, (w-2)/column)
	out := []string{}
	for i := 0; i < len(facts); i += n {
		line := p.text("  ")
		for _, f := range facts[i:min(i+n, len(facts))] {
			line += p.fit(p.fit(p.muted(f[0]), 12)+p.text(f[1]), column)
		}
		out = append(out, line)
	}
	return out
}

func (m *Model) hourPanel(r *weather.Report, w int) []string {
	h := r.Hours[m.hour]
	title := m.stamp(r, h.Time)
	if m.hour == r.NowIndex {
		h, title = r.Current, "Now"
	}
	d := r.Days[m.dayOf(r, m.hour)]
	num := func(v float64, unit string) string { return fmt.Sprintf("%.0f %s", v, unit) }
	wet := fmt.Sprintf("%.0f%%, %s %s", h.Prob, amountOf(h.Rain), r.Units.Rain)
	if h.Snow > 0 {
		wet += fmt.Sprintf(", snow %s %s", amountOf(h.Snow), r.Units.Snow)
	}
	facts := [][2]string{
		{"Feels like", fmt.Sprintf("%.0f°", h.Feels)}, {"Rain", wet},
		{"Wind", num(h.Wind, r.Units.Wind) + " " + h.Compass}, {"Gusts", num(h.Gust, r.Units.Wind)},
		{"Humidity", num(h.Humidity, "%")}, {"Dew point", fmt.Sprintf("%.0f°", h.Dew)},
		{"Clouds", num(h.Cloud, "%")}, {"Visibility", num(h.Visibility, r.Units.Visibility)},
		{"Pressure", num(h.Pressure, "hPa")}, {"UV index", fmt.Sprintf("%.0f", h.UV)},
	}
	if h.Air != nil {
		facts = append(facts, [2]string{"Air index", fmt.Sprintf("%.0f", *h.Air)})
	}
	out := append([]string{m.heading(title + ": " + fmt.Sprintf("%.0f°, %s", h.Temp, h.Text))}, m.pairs(facts, w)...)
	facts = [][2]string{{"High, low", fmt.Sprintf("%.0f°, %.0f°", d.Max, d.Min)}}
	if d.Sunrise > 0 && d.Sunset > 0 {
		facts = append(facts, [2]string{"Sun", m.clock(r, d.Sunrise) + " to " + m.clock(r, d.Sunset)})
	}
	facts = append(facts, [2]string{"Rain", fmt.Sprintf("%.0f%%, %s %s", d.Prob, amountOf(d.Rain), r.Units.Rain)},
		[2]string{"Gusts", num(d.Gust, r.Units.Wind)}, [2]string{"UV index", fmt.Sprintf("%.0f, %s", d.UV, strings.ToLower(d.UVText))})
	if d.Air != nil {
		facts = append(facts, [2]string{"Air, worst", d.AirText})
	}
	if d.Name == "Today" {
		facts = append(facts, [2]string{"Moon", r.Moon.Text})
	}
	return append(append(out, "", m.heading(d.Name+": "+d.Text)), m.pairs(facts, w)...)
}

func (m *Model) airPanel(r *weather.Report, w int) []string {
	p := m.paint
	if r.Air == nil {
		return []string{m.heading("Air"), p.muted("  There is no air data for this place right now.")}
	}
	a := r.Air
	out := []string{m.heading("Air: ") + p.on(a.Band).Bold(true).Render(fmt.Sprintf("%s, %.0f", a.Text, a.Index)) + p.muted("  "+a.ScaleLabel), p.text("  " + a.Advice)}
	if a.Cleanest != "" {
		out = append(out, p.muted("  Cleanest: ")+p.text(a.Cleanest))
	}
	out = append(out, "")
	top := 100.0
	if a.Scale == "us" {
		top = 300
	}
	for _, x := range a.Pollutants {
		n := int(math.Round(math.Min(1, x.Index/top) * 20))
		line := p.fit(p.text("  "+x.Label), 10) + p.on(x.Band).Render(strings.Repeat("━", max(1, n))) + p.on("border").Render(strings.Repeat("─", 20-max(1, n))) +
			p.fit(p.on(x.Band).Render("  "+x.Text), 18) + p.fit(p.text(fmt.Sprintf("%s µg/m³", amountOf(x.Value))), 13)
		if w >= 110 {
			line += p.muted(x.About[:strings.Index(x.About, ".")+1])
		}
		out = append(out, line)
	}
	if len(r.Pollen) > 0 {
		out = append(out, "", m.heading("Pollen")+p.muted("  mean of today, grains/m³"))
		facts := [][2]string{}
		for _, x := range r.Pollen {
			value := fmt.Sprintf("%.0f", x.Value)
			if x.Text != "" {
				value = fmt.Sprintf("%s (%.0f)", strings.ToLower(x.Text), x.Value)
			}
			facts = append(facts, [2]string{x.Label, value})
		}
		out = append(out, m.pairs(facts, w)...)
	}
	out = append(out, "")
	for _, line := range wrap(a.Source+m.calculated(a), w-4) {
		out = append(out, p.muted("  "+line))
	}
	return out
}

// calculated is what the model says, when the index is measured.
func (m *Model) calculated(a *weather.Air) string {
	if a.Calculated == nil {
		return " Beside a busy road the air is worse. M shows what measures around here."
	}
	return fmt.Sprintf(" The model says %.0f.", *a.Calculated)
}

func (m *Model) alertPanel(r *weather.Report, w int) []string {
	p := m.paint
	if len(r.Alerts) == 0 {
		text := "No official warnings for this place."
		if !r.AlertsOK {
			text = "The warnings could not be asked for. That does not mean that there are none."
		}
		return []string{m.heading("Warnings"), p.muted("  " + text)}
	}
	out := []string{}
	for i, a := range r.Alerts {
		if i > 0 {
			out = append(out, "")
		}
		out = append(out, p.on(alertColor(a)).Bold(true).Render("  "+a.Title), p.muted("  "+strings.TrimPrefix(a.Severity+m.alertTime(r, a)+", "+a.Area, ", ")))
		for _, text := range []string{a.Text, a.Advice} {
			for _, line := range wrap(text, w-4) {
				if line != "" {
					out = append(out, p.text("  "+line))
				}
			}
		}
		out = append(out, p.muted("  "+strings.TrimSpace(a.Sender+"  "+a.URL)))
	}
	return out
}

// --- the lists ---

// window is where a list of n starts so that the cursor is within room.
func window(cursor, n, room int) int {
	return min(max(0, cursor-room+1), max(0, n-room))
}

func (m *Model) placesView(w int) []string {
	p := m.paint
	out := []string{m.heading("Places") + p.muted("  the first is home"), ""}
	room := max(1, m.h-4)
	from := window(m.list, len(m.places), room)
	for i := from; i < min(len(m.places), from+room); i++ {
		place := m.places[i]
		name := p.fit(p.bold("  "+place.Name), 22)
		if i == m.list {
			name = p.text(" ") + p.picked().Render(" "+place.Name+" ")
			name = p.fit(name, 22)
		}
		line := name
		if f := m.data[place.ID]; f != nil && f.report != nil {
			r := f.report
			line += p.icon(r.Current.Icon, r.Current.Day).Render(glyph(r.Current.Icon, r.Current.Day)) + p.text(" ") + p.fit(m.degrees(r, r.Current.Temp), 6) + p.fit(p.text(r.Current.Text), 20)
			air := ""
			if r.Air != nil {
				air = p.on(r.Air.Band).Render("● " + r.Air.Text)
			}
			line += p.fit(air, 14)
			if len(r.Alerts) > 0 {
				line += p.on(alertColor(r.Alerts[0])).Render("⚠ ")
			}
		} else {
			line += p.fit("", 42)
		}
		out = append(out, p.fit(line+p.muted(strings.TrimPrefix(strings.TrimPrefix(place.Label(), place.Name), ", ")), w))
	}
	return out
}

func (m *Model) searchView(w int) []string {
	p := m.paint
	out := []string{m.heading("Find a place"), "", p.accent("  / ") + m.inputLine(), ""}
	for i, f := range m.found {
		label := strings.Trim(strings.Join([]string{f.Region, f.Country}, ", "), ", ")
		if i == m.pick {
			out = append(out, p.text("   ")+p.picked().Render(" "+f.Name+" ")+p.muted(" "+label))
			continue
		}
		out = append(out, p.text("    "+f.Name)+p.muted("  "+label))
	}
	if len(m.found) == 0 && m.asked != "" && m.asked == m.query() {
		out = append(out, p.muted("    Nothing by that name."))
	}
	switch {
	case m.streets && m.asked == m.query():
		out = append(out, "", p.muted("    Addresses: © OpenStreetMap contributors"))
	case len([]rune(m.query())) >= 3:
		out = append(out, "", p.muted("    A street or a district? ctrl-o asks OpenStreetMap for it."))
	}
	if len(m.places) == 0 && len(m.input) == 0 {
		out = append(out, p.muted("    Welcome. Type the name of where you are."))
	}
	_ = w
	return out
}

func (m *Model) themeView(w int) []string {
	p := m.paint
	out := []string{m.heading("Themes"), ""}
	names := themes.Names()
	room := max(1, m.h-4)
	from := window(m.list, len(names), room)
	for i := from; i < min(len(names), from+room); i++ {
		label, dots := "As the terminal is", ""
		if t, ok := themes.Find(names[i], m.dark); ok && names[i] != themes.System {
			label = t.Label
			q := paint{t}
			for _, role := range []string{"text", "accent", "good", "moderate", "very_poor", "rain", "sun"} {
				dots += q.on(role).Render("● ")
			}
		}
		if i == m.list {
			out = append(out, p.fit(p.text(" ")+p.picked().Render(" "+label+" "), 26)+dots)
			continue
		}
		out = append(out, p.fit(p.text("  "+label), 26)+dots)
	}
	_ = w
	return out
}

var helpText = [][2]string{
	{"", "Move in time"},
	{"h l", "an hour back, on"},
	{"b w", "six hours back, on"},
	{"k j", "a day back, on"},
	{"0 $", "first, last hour of the day"},
	{"gg n", "now"},
	{"G", "the last day; 3G the third"},
	{"", "Places"},
	{"tab gt L", "the next place; 3gt the third"},
	{"S-tab gT H", "the one before"},
	{"p", "all places, side by side"},
	{"/", "find and add one; ctrl-o finds streets and districts"},
	{"dd u J K R", "in the list: remove, undo, move down, up, rename"},
	{"", "See more"},
	{"enter", "all about the hour and its day"},
	{"a", "air and pollen"},
	{"M", "the devices that measure the air; enter takes one"},
	{"W", "official warnings"},
	{"esc", "back to the days"},
	{"", "The rest"},
	{"r", "ask again"},
	{"y", "copy the weather in a line"},
	{"T", "themes"},
	{":", "commands; tab completes them"},
	{"q", "leave"},
	{"", "A number before a key repeats it: 3j is three days on."},
	{"", "Commands"},
}

func (m *Model) helpView(w int) []string {
	p := m.paint
	out := []string{}
	for _, row := range helpText {
		if row[0] == "" {
			if len(out) > 0 {
				out = append(out, "")
			}
			out = append(out, m.heading(row[1]))
			continue
		}
		out = append(out, p.fit(p.bold("  "+row[0]), 16)+p.text(row[1]))
	}
	for _, c := range commands {
		out = append(out, p.fit(p.bold("  :"+c.name)+p.muted(" "+c.args), 20)+p.text(c.about))
	}
	out = append(out, "", p.muted("  Weather data by Open-Meteo.com (CC BY 4.0). Air and pollen: CAMS ENSEMBLE,"),
		p.muted("  Copernicus. Places: GeoNames, © OpenStreetMap. Warnings: the national services, by KDE's alert server."),
		p.muted("  Measurements: Sensor.Community (DbCL), and the World Air Quality Index with its stations."))
	_ = w
	return m.scrolled(out, m.h-1)
}
