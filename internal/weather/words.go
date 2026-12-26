package weather

import (
	"fmt"
	"math"
	"strings"
)

// An hour counts as wet when rain is likelier than not to be noticed.
const (
	wetProb = 40
	wetRain = 0.1 // mm
)

func wet(h Hour) bool { return h.Rain >= wetRain && h.Prob >= wetProb }

// clock is a time of day as this report writes it.
func (b *builder) clock(unix int64) string {
	t := b.time(unix)
	if b.r.Clock == 24 {
		return t.Format("15:04")
	}
	if t.Minute() == 0 {
		return t.Format("3 pm")
	}
	return t.Format("3:04 pm")
}

// words writes the sentences, which are the point of the whole report.
func (b *builder) words() {
	b.r.Headline = b.headline()
	b.r.Soon = b.soon()
	b.r.Best = b.best()
}

// fall names what falls in a stretch of hours: "Light rain", "Snow",
// "Thunderstorms".
func fall(hours []Hour) string {
	worst, most := CodeFor(hours[0].Code), 0.0
	storm, storms := false, 0
	for _, h := range hours {
		if c := CodeFor(h.Code); c.Rank > worst.Rank {
			worst = c
		}
		if h.Code >= 95 {
			storm = true
			storms++
		}
		most = math.Max(most, h.Rain)
	}
	if storm {
		if len(hours) > 1 && storms*2 < len(hours) {
			return "Rain and thunderstorms" // some of it only
		}
		return "Thunderstorms"
	}
	kind, light, heavy := "rain", 2.5, 7.6
	switch worst.Wet {
	case "snow":
		kind, light, heavy = "snow", 1, 2.5
	case "ice":
		return "Freezing rain"
	}
	switch {
	case most < light:
		return "Light " + kind
	case most >= heavy:
		return "Heavy " + kind
	}
	return strings.ToUpper(kind[:1]) + kind[1:]
}

// headline is the rain of the next 24 hours in one sentence.
func (b *builder) headline() string {
	from := b.r.NowIndex
	end := min(from+24, len(b.metric))
	start := from
	for start < end && !wet(b.metric[start]) {
		start++
	}
	if start == end {
		return "Dry for the next 24 hours"
	}
	stop, prob := start, 0.0
	for stop < end && wet(b.metric[stop]) {
		prob = math.Max(prob, b.metric[stop].Prob)
		stop++
	}
	what := fall(b.metric[start:stop])
	until := b.metric[stop-1].Time + 3600
	switch {
	case start == from && stop == end:
		return what + " for the next 24 hours"
	case start == from:
		return what + " until " + b.clock(until) + b.dayWord(until-1)
	}
	first := b.metric[start].Time
	if day := b.dayWord(first); day != "" {
		return fmt.Sprintf("%s%s from %s to %s, %.0f%%", what, day, b.clock(first), b.clock(until), prob)
	}
	return fmt.Sprintf("%s from %s to %s%s, %.0f%%", what, b.clock(first), b.clock(until), b.dayWord(until-1), prob)
}

// dayWord is " tomorrow" when the time is not today.
func (b *builder) dayWord(unix int64) string {
	if b.time(unix).Format("2006-01-02") != b.time(b.now).Format("2006-01-02") {
		return " tomorrow"
	}
	return ""
}

// soon says when the rain begins or ends, if it does within two hours.
// A quarter's rain fell in the 15 minutes before its time. It counts only
// in an hour in which rain is likely, so that this and the headline do
// not contradict each other.
func (b *builder) soon() Soon {
	out := Soon{Rain: []float64{}}
	q := b.f.Quarters
	times := q["time"]
	first := true
	wetNow := false
	for i, t := range times {
		if t == nil || int64(*t) <= b.now {
			continue
		}
		v := q.or0("precipitation", i)
		out.Rain = append(out.Rain, v)
		start := int64(*t) - 900
		is := v >= wetRain && b.likely(start)
		if first {
			first, wetNow = false, is
			continue
		}
		if out.Text == "" && is != wetNow {
			minutes := max(5, int(math.Round(float64(start-b.now)/300))*5)
			out.Text = fmt.Sprintf("Rain in about %d minutes", minutes)
			if wetNow {
				out.Text = fmt.Sprintf("Rain stops in about %d minutes", minutes)
			}
			if CodeFor(b.r.Current.Code).Wet == "snow" || b.r.Current.Temp < 0.5 {
				out.Text = strings.Replace(out.Text, "Rain", "Snow", 1)
			}
		}
	}
	return out
}

// likely says whether rain is, in the hour a time is in.
func (b *builder) likely(unix int64) bool {
	for _, h := range b.metric {
		if h.Time <= unix && unix < h.Time+3600 {
			return h.Prob >= wetProb
		}
	}
	return false
}

// comparedTo is today's high against yesterday's.
func comparedTo(diff float64, units string) string {
	if units == "us" {
		diff = diff * 9 / 5
	}
	n := math.Round(math.Abs(diff))
	switch {
	case n < 2:
		return "About as warm as yesterday"
	case diff > 0:
		return fmt.Sprintf("%.0f° warmer than yesterday", n)
	}
	return fmt.Sprintf("%.0f° colder than yesterday", n)
}

// bother is how much an hour gets in the way of being outside. It only
// orders the hours of one day against each other and is never shown: it
// is not a measure of health. The air counts always, the sun when it
// burns, the temperature away from mild, and gusts.
func bother(h Hour) float64 {
	sum := h.Prob / 4
	if h.Air != nil {
		sum += *h.Air
	}
	sum += math.Max(0, h.UV-5) * 8
	sum += math.Max(0, math.Abs(h.Feels-19)-6) * 1.5
	sum += math.Max(0, h.Gust-40)
	return sum
}

// best finds the time to go outside: the daylight hours that are dry and
// where the air, the sun, the wind and the temperature bother least.
func (b *builder) best() Window {
	hours, day := b.daylight()
	if len(hours) < 2 {
		return Window{}
	}
	dry := []Hour{}
	for _, h := range hours {
		if !wet(h) && h.Code < 95 {
			dry = append(dry, h)
		}
	}
	if len(dry) == 0 {
		return Window{Text: "No dry daylight hours " + strings.ToLower(day)}
	}
	// The best two hours in a row, or the best one where there are no two.
	low, from, to := math.Inf(1), 0, 0
	for i, h := range dry {
		if i+1 < len(dry) && dry[i+1].Time == h.Time+3600 {
			if v := (bother(h) + bother(dry[i+1])) / 2; v < low {
				low, from, to = v, i, i+1
			}
		}
	}
	for i, h := range dry {
		if v := bother(h); math.IsInf(low, 1) || (from == to && v < low) {
			low, from, to = v, i, i
		}
	}
	// Widen while the neighbours are about as good.
	const about = 6
	for from > 0 && dry[from-1].Time == dry[from].Time-3600 && bother(dry[from-1]) <= low+about {
		from--
	}
	for to+1 < len(dry) && dry[to+1].Time == dry[to].Time+3600 && bother(dry[to+1]) <= low+about {
		to++
	}
	w := Window{From: dry[from].Time, To: dry[to].Time + 3600}
	if to-from+1 == len(hours) {
		w.Text = "Any time " + strings.ToLower(day) + " until dark"
		if day != "Today" {
			w.Text = "Any time tomorrow"
		}
		return w
	}
	w.Text = b.clock(w.From) + " to " + b.clock(w.To)
	if w.From <= b.now {
		w.Text = "Now until " + b.clock(w.To)
	}
	if day != "Today" {
		w.Text = "Tomorrow, " + w.Text
	}
	return w
}

// daylight is what is left of today's daylight, or tomorrow's when less
// than two hours are.
func (b *builder) daylight() ([]Hour, string) {
	for i, name := range []string{"Today", "Tomorrow"} {
		if i >= len(b.r.Days) {
			break
		}
		out := []Hour{}
		for _, h := range b.metric[b.r.NowIndex:] {
			if h.Day && b.time(h.Time).Format("2006-01-02") == b.r.Days[i].Date {
				out = append(out, h)
			}
		}
		if len(out) >= 2 {
			return out, name
		}
	}
	return nil, ""
}

// cleanest is the best three hours of air within the next 24, when they
// are worth waiting for.
func (b *builder) cleanest() string {
	next := []Hour{}
	for _, h := range b.metric[b.r.NowIndex:min(b.r.NowIndex+24, len(b.metric))] {
		if h.Air == nil {
			break
		}
		next = append(next, h)
	}
	if len(next) < 6 {
		return ""
	}
	low, high, at := math.Inf(1), 0.0, 0
	for i, h := range next {
		high = math.Max(high, *h.Air)
		if i+2 < len(next) {
			if sum := (*h.Air + *next[i+1].Air + *next[i+2].Air) / 3; sum < low {
				low, at = sum, i
			}
		}
	}
	if high-low < b.scale.Bands[0].Top/2 {
		return ""
	}
	from := next[at].Time
	return b.clock(from) + " to " + b.clock(from+3*3600) + b.dayWord(from)
}
