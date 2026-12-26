package places

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

var t0 = time.UnixMilli(1_800_000_000_000)

func names(l *List) string {
	s := ""
	for _, p := range l.Shown() {
		s += p.Name
	}
	return s
}

func abc() *List {
	l := &List{}
	for i, n := range []string{"A", "B", "C", "D"} {
		l.Add(New(n, "", "", float64(i), 0), t0)
	}
	return l
}

func TestSharedCases(t *testing.T) {
	data, err := os.ReadFile("../../testdata/sync.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Cases []struct {
			Name       string
			A, B, Want []Place
		}
	}
	if err := json.Unmarshal(data, &f); err != nil || len(f.Cases) == 0 {
		t.Fatal(err)
	}
	for _, c := range f.Cases {
		for _, got := range [][]Place{Merge(c.A, c.B), Merge(c.B, c.A), Merge(Merge(c.A, c.B), c.B)} {
			if !reflect.DeepEqual(got, c.Want) {
				t.Errorf("%s: %+v", c.Name, got)
			}
		}
	}
}

func TestMove(t *testing.T) {
	for _, c := range []struct {
		from, to int
		want     string
	}{{0, 3, "BCDA"}, {3, 0, "DABC"}, {1, 2, "ACBD"}, {2, 1, "ACBD"}, {1, 9, "ABCD"}, {2, 2, "ABCD"}} {
		l := abc()
		l.Move(c.from, c.to, t0.Add(time.Second))
		if got := names(l); got != c.want {
			t.Errorf("%d to %d: %s, want %s", c.from, c.to, got, c.want)
		}
	}
	l := abc() // the numbers between two neighbours run out
	for i := range 200 {
		before := names(l)
		l.Move(2, 1, t0.Add(time.Duration(i)*time.Second))
		if after := names(l); after == before {
			t.Fatalf("move %d did nothing: %s", i, after)
		}
	}
}

func TestAddAndRemove(t *testing.T) {
	l := abc()
	l.Add(New("A again", "", "", 0.001, 0), t0)
	if got := names(l); got != "ABCD" {
		t.Error(got)
	}
	l.Remove("0.00,0.00", t0)
	l.Add(New("A", "", "", 0, 0), t0) // same millisecond: still the later one
	if got := names(l); got != "BCDA" {
		t.Error(got)
	}
	if len(l.All) != 4 {
		t.Errorf("%d entries", len(l.All))
	}
}

// Two devices and a server: whatever was done on either is on both.
func TestTwoDevices(t *testing.T) {
	var server []Place
	phone, laptop := abc(), &List{}
	now := t0
	sync := func(l *List) {
		now = now.Add(time.Minute)
		sent := append([]Place{}, l.All...)
		got, err := Accept(server, sent, now)
		if err != nil {
			t.Fatal(err)
		}
		server = got
		l.Adopt(got, sent)
	}
	sync(phone)
	sync(laptop)
	laptop.Remove("1.00,0.00", now)
	phone.Move(3, 0, now)
	sync(laptop)
	sync(phone)
	sync(laptop)
	if a, b := names(phone), names(laptop); a != "DAC" || b != a {
		t.Errorf("phone %s, laptop %s", a, b)
	}
}

func TestAdoptKeepsWhatHappenedMeanwhile(t *testing.T) {
	l := abc()
	sent := append([]Place{}, l.All...)
	l.Remove("0.00,0.00", t0.Add(time.Second))
	l.Adopt(sent, sent)
	if got := names(l); got != "BCD" {
		t.Error(got)
	}
}

func TestAccept(t *testing.T) {
	p := New("A", "", "", 1, 2)
	p.Updated = t0.AddDate(1, 0, 0).UnixMilli()
	got, err := Accept(nil, []Place{p}, t0)
	if err != nil || got[0].Updated > t0.Add(ahead).UnixMilli() {
		t.Errorf("a clock ahead was believed: %v %v", got, err)
	}
	gone := p
	gone.Deleted = true
	got, _ = Accept(got, []Place{gone}, t0)
	if got, _ = Accept(got, []Place{p}, t0); got[0].Deleted {
		t.Error("removed and brought back by a device whose clock is ahead: it stays removed")
	}
	old := New("B", "", "", 3, 4)
	old.Deleted, old.Updated = true, 1
	if got, _ := Accept([]Place{old}, nil, t0); len(got) != 0 {
		t.Error("an old deletion was kept")
	}
	bad := p
	bad.ID = "x"
	if _, err := Accept(nil, []Place{bad}, t0); err == nil {
		t.Error("an id that is not the place's was taken")
	}
	if _, err := Accept(nil, make([]Place, 4*Max+1), t0); err == nil {
		t.Error("a list without end was taken")
	}
}

func TestIDOf(t *testing.T) {
	if got := IDOf(-0.001, 12.345); got != "0.00,12.35" && got != "0.00,12.34" {
		t.Error(got)
	}
}

func TestFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "places.json")
	if l, err := Load(path); err != nil || len(l.All) != 0 {
		t.Fatal(l, err)
	}
	if err := abc().Save(path); err != nil {
		t.Fatal(err)
	}
	l, err := Load(path)
	if err != nil || names(l) != "ABCD" {
		t.Error(l, err)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Error(fi.Mode())
	}
}

func TestRename(t *testing.T) {
	l := abc()
	id := l.Shown()[1].ID
	if !l.Rename(id, "  My\nhome\x1b ", t0) || names(l) != "AMy homeCD" {
		t.Errorf("%q", names(l))
	}
	p, ok := l.At(id)
	if !ok || !p.Valid() || p.Updated <= t0.UnixMilli() {
		t.Errorf("the others would not hear of it: %+v", p)
	}
	if l.Rename(id, " \n ", t0) || l.Rename("9.00,9.00", "X", t0) {
		t.Error("renamed to nothing, or what is not there")
	}
	if p := New(CleanName(strings.Repeat("𓀀", 300)), "", "", 1, 2); !p.Valid() {
		t.Error("a long name would stop the sync")
	}
}
