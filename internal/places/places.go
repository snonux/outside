// Package places keeps the list of places and brings two copies of it
// together. The list lives on each device; the server has one too. None
// of them is the master: each entry says when it was last changed, and
// the later change wins, whoever made it.
package places

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Place is one saved place. The first of the list is home.
type Place struct {
	// ID is made from the coordinates, so that the same town added on
	// two devices is one entry and not two.
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Region  string  `json:"region,omitempty"`
	Country string  `json:"country,omitempty"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	// Pos orders the list. A move gives one entry a number between its
	// new neighbours, so it changes one entry and not the whole list.
	Pos     float64 `json:"pos"`
	Updated int64   `json:"updated"`           // milliseconds
	Deleted bool    `json:"deleted,omitempty"` // kept, so that the others hear of it
}

const (
	// Max bounds the list, for the server's sake.
	Max = 100
	// forget is how long a deletion is remembered. A device that was
	// away for longer brings a deleted place back.
	forget = 400 * 24 * time.Hour
	// ahead is how far a device's clock may run before it is corrected:
	// one from next year would otherwise win every argument until then.
	ahead = 5 * time.Minute
)

// IDOf names a place by where it is, to about a kilometre.
func IDOf(lat, lon float64) string {
	r := func(v float64) float64 { return math.Round(v*100)/100 + 0 }
	return fmt.Sprintf("%.2f,%.2f", r(lat), r(lon))
}

// New makes a place; List.Add gives it its position.
func New(name, region, country string, lat, lon float64) Place {
	return Place{ID: IDOf(lat, lon), Name: name, Region: region, Country: country, Lat: lat, Lon: lon}
}

// Label is the name with where that is.
func (p Place) Label() string {
	parts := []string{p.Name}
	for _, s := range []string{p.Region, p.Country} {
		if s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, ", ")
}

// Valid says whether an entry from elsewhere can be kept.
func (p Place) Valid() bool {
	return p.ID == IDOf(p.Lat, p.Lon) && p.Name != "" && len(p.Name) <= 200 && len(p.Region) <= 200 && len(p.Country) <= 200 &&
		math.Abs(p.Lat) <= 90 && math.Abs(p.Lon) <= 180 && math.Abs(p.Pos) < 1e12 && p.Updated >= 0
}

// List is the places with the deleted ones among them.
type List struct {
	All []Place `json:"places"`
}

// Shown are the places a person sees, in their order.
func (l *List) Shown() []Place {
	out := []Place{}
	for _, p := range l.All {
		if !p.Deleted {
			out = append(out, p)
		}
	}
	sortPlaces(out)
	return out
}

func sortPlaces(ps []Place) {
	sort.Slice(ps, func(i, j int) bool {
		if ps[i].Pos != ps[j].Pos {
			return ps[i].Pos < ps[j].Pos
		}
		return ps[i].ID < ps[j].ID
	})
}

// Put stores an entry as changed now.
func (l *List) Put(p Place, now time.Time) {
	for i := range l.All {
		if l.All[i].ID == p.ID {
			// Never earlier than what is there, whatever the clocks say.
			p.Updated = max(now.UnixMilli(), l.All[i].Updated+1)
			l.All[i] = p
			return
		}
	}
	p.Updated = now.UnixMilli()
	l.All = append(l.All, p)
}

// At is the shown place that has an id, if there is one.
func (l *List) At(id string) (Place, bool) {
	for _, p := range l.Shown() {
		if p.ID == id {
			return p, true
		}
	}
	return Place{}, false
}

// Same says that a place was not added because another one is there: two
// streets of one quarter are the same place, and the weather is too.
func Same(sought, there Place) string {
	return fmt.Sprintf("%s is within about a kilometre of %s, which is in the list already", sought.Name, there.Name)
}

// Add puts a place at the end; one that is there already stays where it
// is. It is false when the list is full.
func (l *List) Add(p Place, now time.Time) bool {
	shown := l.Shown()
	for _, q := range shown {
		if q.ID == p.ID {
			return true
		}
	}
	if len(shown) >= Max {
		return false
	}
	p.Pos = 1
	if len(shown) > 0 {
		p.Pos = shown[len(shown)-1].Pos + 1
	}
	l.Put(p, now)
	return true
}

// MaxName is how many characters a person's own name for a place may
// have: at most 200 bytes, which is what Valid allows, in any script.
const MaxName = 50

// CleanName makes a typed name fit to be kept: one line, not too long.
func CleanName(name string) string {
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, name))
	if r := []rune(name); len(r) > MaxName {
		name = strings.TrimSpace(string(r[:MaxName]))
	}
	return name
}

// Rename gives a place a name of one's own ("Home"). It stays the same
// place with the same id. False: nothing is left of the name, or there
// is no such place.
func (l *List) Rename(id, name string, now time.Time) bool {
	name = CleanName(name)
	for _, p := range l.All {
		if p.ID == id && !p.Deleted && name != "" {
			if p.Name != name {
				p.Name = name
				l.Put(p, now)
			}
			return true
		}
	}
	return false
}

// Remove marks a place as deleted.
func (l *List) Remove(id string, now time.Time) {
	for _, p := range l.All {
		if p.ID == id && !p.Deleted {
			p.Deleted = true
			l.Put(p, now)
			return
		}
	}
}

// Move puts the place at one index of the shown list to another.
func (l *List) Move(from, to int, now time.Time) {
	shown := l.Shown()
	if from < 0 || from >= len(shown) || to < 0 || to >= len(shown) || from == to {
		return
	}
	p := shown[from]
	rest := append(append([]Place{}, shown[:from]...), shown[from+1:]...)
	before, after := 0.0, 0.0
	switch {
	case to == 0:
		after = rest[0].Pos
		before = after - 2
	case to == len(rest):
		before = rest[to-1].Pos
		after = before + 2
	default:
		before, after = rest[to-1].Pos, rest[to].Pos
	}
	mid := (before + after) / 2
	if mid > before && mid < after {
		p.Pos = mid
		l.Put(p, now)
		return
	}
	// Two neighbours with the same number, or none left between them:
	// number the whole list.
	order := append(append(append([]Place{}, rest[:to]...), p), rest[to:]...)
	for i, q := range order {
		q.Pos = float64(i + 1)
		l.Put(q, now)
	}
}

// newer says whether a wins over b, the same place on two devices. The
// rule must give the same answer on both, so an equal time is settled
// by the content: a deletion first, then by its text.
func newer(a, b Place) bool {
	if a.Updated != b.Updated {
		return a.Updated > b.Updated
	}
	if a.Deleted != b.Deleted {
		return a.Deleted
	}
	if a.Pos != b.Pos {
		return a.Pos < b.Pos
	}
	return a.Name < b.Name
}

// Merge brings two lists together. The order of the arguments does not
// matter, and merging twice changes nothing.
func Merge(a, b []Place) []Place {
	byID := map[string]Place{}
	for _, list := range [][]Place{a, b} {
		for _, p := range list {
			if old, ok := byID[p.ID]; !ok || newer(p, old) {
				byID[p.ID] = p
			}
		}
	}
	out := make([]Place, 0, len(byID))
	for _, p := range byID {
		out = append(out, p)
	}
	sortPlaces(out)
	return out
}

// Accept is what the server does with a list sent to it: unusable
// entries are refused, times ahead of the clock corrected, old deletions
// forgotten.
func Accept(mine, sent []Place, now time.Time) ([]Place, error) {
	if len(sent) > 4*Max {
		return nil, errors.New("too many places")
	}
	limit := now.Add(ahead).UnixMilli()
	have := map[string]Place{}
	for _, p := range mine {
		have[p.ID] = p
	}
	in := make([]Place, 0, len(sent))
	for _, p := range sent {
		if !p.Valid() {
			return nil, fmt.Errorf("the place %q is not valid", p.ID)
		}
		if p.Updated > limit {
			p.Updated = limit
			// Two changes in a row from such a device get the same time
			// here; the one that comes second is still the later one.
			old := have[p.ID]
			same := p
			same.Updated = old.Updated
			if old.Updated >= limit && old != same {
				p.Updated = old.Updated + 1
			}
		}
		in = append(in, p)
	}
	merged := Merge(mine, in)
	out := []Place{}
	shown := 0
	for _, p := range merged {
		if p.Deleted && p.Updated < now.Add(-forget).UnixMilli() {
			continue
		}
		if !p.Deleted {
			shown++
		}
		out = append(out, p)
	}
	if shown > Max {
		return nil, fmt.Errorf("more than %d places", Max)
	}
	return out, nil
}

// Adopt takes the server's answer into a device's list. sent is what the
// device sent: what was changed while the answer was on its way is newer
// than it and stays.
func (l *List) Adopt(answer, sent []Place) {
	was := map[string]Place{}
	for _, p := range sent {
		was[p.ID] = p
	}
	byID := map[string]Place{}
	for _, p := range answer {
		byID[p.ID] = p
	}
	for _, p := range l.All {
		if old, ok := was[p.ID]; !ok || old != p {
			byID[p.ID] = p
		}
	}
	l.All = l.All[:0]
	for _, p := range byID {
		l.All = append(l.All, p)
	}
	sortPlaces(l.All)
}

// Load reads a list; a missing file is an empty one.
func Load(path string) (*List, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &List{All: []Place{}}, nil
	}
	if err != nil {
		return nil, err
	}
	l := &List{}
	if err := json.Unmarshal(data, l); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return l, nil
}

// Save writes the list; the old one stays until the new one is whole.
func (l *List) Save(path string) error {
	data, err := json.MarshalIndent(l, "", " ")
	if err != nil {
		return err
	}
	return WriteFile(path, data)
}

// WriteFile replaces a file in one step, readable by its owner only.
func WriteFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".new-*") // mode 0600
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
