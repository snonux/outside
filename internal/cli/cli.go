// Package cli is the command line of the terminal client. Without
// arguments it is the screen (package tui); the commands are for
// scripts, status bars and a quick look.
package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"git.buetow.org/outside/internal/app"
	"git.buetow.org/outside/internal/places"
	"git.buetow.org/outside/internal/remote"
	"git.buetow.org/outside/internal/tui"
	"git.buetow.org/outside/internal/version"
	"git.buetow.org/outside/internal/weather"
)

const usage = `outside: the weather and the air

  outside                    the screen; ? lists its keys
  outside line [PLACE]       one line, for a status bar
  outside show [PLACE]       today and the days ahead (--json: all of it)
  outside places             list the saved places
  outside places add NAME    add the first that is found ("42.70, 23.32" works too)
  outside places add --address ADDRESS
                             add a street, a district or a house; it is looked
                             for with OpenStreetMap, and kept to a kilometre
  outside places name NAME NEW NAME
                             call one as you like ("Home")
  outside places rm NAME     remove one
  outside devices [PLACE]    what measures the air around it
  outside login URL          keep the places in step with an Outside server
  outside logout             forget the server
  outside sync               do it now
  outside version

PLACE is the beginning of a saved place's name, or any other place's name.
Without it the first saved place is shown. Everything but login and sync
works without a server.
`

// Main runs one command and returns its exit code.
func Main(args []string, in io.Reader, out, errOut io.Writer) int {
	err := run(args, in, out)
	if err != nil {
		fmt.Fprintln(errOut, "outside:", err)
		return 1
	}
	return 0
}

func run(args []string, in io.Reader, out io.Writer) error {
	name := ""
	if len(args) > 0 {
		name, args = args[0], args[1:]
	}
	switch name {
	case "help", "-h", "--help":
		_, err := io.WriteString(out, usage)
		return err
	case "version", "--version":
		_, err := fmt.Fprintln(out, version.Version)
		return err
	}
	a, err := app.Open()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	return command(ctx, a, name, args, in, out)
}

// command is one that needs the settings and the places.
func command(ctx context.Context, a *app.App, name string, args []string, in io.Reader, out io.Writer) error {
	switch name {
	case "":
		return tui.Run(a)
	case "line":
		p, r, err := report(ctx, a, strings.Join(args, " "))
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, tui.Line(p, r))
		return err
	case "show":
		return show(ctx, a, args, out)
	case "devices":
		return devices(ctx, a, strings.Join(args, " "), out)
	case "places":
		return placesCommand(ctx, a, args, out)
	case "login":
		return login(ctx, a, args, in, out)
	case "logout":
		return logout(a, out)
	case "sync":
		if !a.HasServer() {
			return errors.New("no server is set: outside login URL")
		}
		if err := a.Sync(ctx); err != nil {
			return err
		}
		_, err := fmt.Fprintf(out, "%d places, in step with the server\n", len(a.Places()))
		return err
	}
	return fmt.Errorf("there is no command %q; outside help lists them", name)
}

func logout(a *app.App, out io.Writer) error {
	for _, key := range []string{"server", "password", "password_cmd"} {
		if err := a.Config.Set(key, ""); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(out, "The server is forgotten; the places stay.")
	return err
}

// report finds the place meant and gets its forecast. An older forecast
// is better than none: a status bar should not go blank with the network.
func report(ctx context.Context, a *app.App, name string) (places.Place, *weather.Report, error) {
	p, err := placeFor(ctx, a, name)
	if err != nil {
		return p, nil, err
	}
	raw, err := a.Fetch(ctx, p, false)
	if raw == nil {
		return p, nil, err
	}
	r, err := a.Report(raw)
	return p, r, err
}

func placeFor(ctx context.Context, a *app.App, name string) (places.Place, error) {
	if name == "" {
		if all := a.Places(); len(all) > 0 {
			return all[0], nil
		}
		return places.Place{}, errors.New("no place is saved yet: outside places add NAME")
	}
	if p, ok := a.Find(name); ok {
		return p, nil
	}
	return search(ctx, a, name)
}

func search(ctx context.Context, a *app.App, name string) (places.Place, error) {
	return first(ctx, a.Search, name)
}

// first is the best answer of a search, for places or for addresses.
func first(ctx context.Context, search func(context.Context, string) ([]weather.Found, error), name string) (places.Place, error) {
	found, err := search(ctx, name)
	if err != nil {
		return places.Place{}, err
	}
	if len(found) == 0 {
		return places.Place{}, fmt.Errorf("no place is called %q", name)
	}
	f := found[0]
	return places.New(f.Name, f.Region, f.Country, f.Lat, f.Lon), nil
}

func show(ctx context.Context, a *app.App, args []string, out io.Writer) error {
	asJSON := false
	name := []string{}
	for _, s := range args {
		if s == "--json" {
			asJSON = true
		} else {
			name = append(name, s)
		}
	}
	p, r, err := report(ctx, a, strings.Join(name, " "))
	if err != nil {
		return err
	}
	if asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", " ")
		return enc.Encode(struct {
			Place places.Place `json:"place"`
			*weather.Report
		}{p, r})
	}
	return text(p, r, out)
}

// text is a report without a screen: plain, for a pipe or a small look.
func text(p places.Place, r *weather.Report, out io.Writer) error {
	b := &strings.Builder{}
	c := r.Current
	fmt.Fprintf(b, "%s\n%.0f%s, %s, feels like %.0f°. Wind %.0f %s %s.\n", p.Label(), c.Temp, r.Units.Temp, strings.ToLower(c.Text), c.Feels, c.Wind, r.Units.Wind, c.Compass)
	for _, alert := range r.Alerts {
		fmt.Fprintf(b, "Warning: %s\n", alert.Title)
	}
	fmt.Fprintf(b, "%s.\n", r.Headline)
	if r.Best.Text != "" {
		fmt.Fprintf(b, "Best time outside: %s.\n", r.Best.Text)
	}
	if r.Air != nil {
		fmt.Fprintf(b, "Air: %s (%.0f, %s). %s\n", strings.ToLower(r.Air.Text), r.Air.Index, r.Air.ScaleLabel, r.Air.Advice)
		fmt.Fprintf(b, "%s\n", r.Air.Source)
	}
	fmt.Fprintln(b)
	for _, d := range r.Days {
		fmt.Fprintf(b, "%-10s %4.0f° %4.0f°  %3.0f%%  %s\n", d.Name, d.Min, d.Max, d.Prob, d.Text)
	}
	if r.Model != "" {
		fmt.Fprintf(b, "\nForecast: %s.", r.Model)
	}
	fmt.Fprintf(b, "\nWeather data by Open-Meteo.com, air by CAMS ENSEMBLE (Copernicus).\n")
	_, err := io.WriteString(out, b.String())
	return err
}

func devices(ctx context.Context, a *app.App, name string, out io.Writer) error {
	p, err := placeFor(ctx, a, name)
	if err != nil {
		return err
	}
	found, err := a.Devices(ctx, p)
	for _, d := range found {
		index := "-"
		if d.Index != nil {
			index = fmt.Sprintf("%.0f %s", *d.Index, d.Scale)
		}
		fmt.Fprintf(out, "%5.1f km %-2s  %-7s %-32s", d.Km, d.Direction(p.Lat, p.Lon), index, d.Name)
		for _, key := range []string{"pm2_5", "pm10", "nitrogen_dioxide", "ozone", "sulphur_dioxide"} {
			if v, ok := d.Values[key]; ok {
				fmt.Fprintf(out, "  %s %.1f", key, v)
			}
		}
		fmt.Fprintln(out)
	}
	return err
}

func placesCommand(ctx context.Context, a *app.App, args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "list" {
		for i, p := range a.Places() {
			fmt.Fprintf(out, "%d  %s\n", i+1, p.Label())
		}
		return nil
	}
	verb, args := args[0], args[1:]
	if len(args) == 0 {
		return errors.New("which place?")
	}
	var said string
	var err error
	switch verb {
	case "add":
		said, err = addPlace(ctx, a, args)
	case "name", "rename":
		said, err = renamePlace(a, args)
	case "rm":
		said, err = removePlace(a, strings.Join(args, " "))
	default:
		return fmt.Errorf("places can add, name and rm, not %q", verb)
	}
	if err != nil {
		return err
	}
	fmt.Fprintln(out, said)
	if err := a.Sync(ctx); err != nil {
		fmt.Fprintf(out, "Not synced yet: %v\n", err)
	}
	return nil
}

// The three edits of the list say what they did.

func addPlace(ctx context.Context, a *app.App, args []string) (string, error) {
	find := a.Search
	if args[0] == "--address" {
		find, args = a.Addresses, args[1:]
	}
	p, err := first(ctx, find, strings.Join(args, " "))
	if err != nil {
		return "", err
	}
	said, full := "added: "+p.Label(), false
	err = a.Edit(func(l *places.List, now time.Time) {
		if there, ok := l.At(p.ID); ok {
			said = "already there: " + there.Label()
			if there.Name != p.Name {
				said = places.Same(p, there)
			}
		}
		full = !l.Add(p, now)
	})
	if full {
		return "", fmt.Errorf("%d places are enough", places.Max)
	}
	return said, err
}

func renamePlace(a *app.App, args []string) (string, error) {
	p, ok := a.Find(args[0])
	if !ok {
		return "", fmt.Errorf("no saved place is called %q", args[0])
	}
	name := places.CleanName(strings.Join(args[1:], " "))
	if name == "" {
		return "", errors.New("which name? For example: outside places name Sofia Home")
	}
	err := a.Edit(func(l *places.List, now time.Time) { l.Rename(p.ID, name, now) })
	return p.Name + " is now " + name, err
}

func removePlace(a *app.App, name string) (string, error) {
	p, ok := a.Find(name)
	if !ok {
		return "", fmt.Errorf("no saved place is called %q", name)
	}
	err := a.Edit(func(l *places.List, now time.Time) { l.Remove(p.ID, now) })
	return "removed: " + p.Label(), err
}

// login checks address and password against the server before it keeps
// them.
func login(ctx context.Context, a *app.App, args []string, in io.Reader, out io.Writer) error {
	if len(args) != 1 {
		return errors.New("the address of the server is needed: outside login https://outside.example.org")
	}
	fmt.Fprint(out, "Password: ")
	password, err := readPassword(in)
	fmt.Fprintln(out)
	if err != nil {
		return err
	}
	c, err := remote.New(args[0], password)
	if err != nil {
		return err
	}
	if err := a.SyncWith(ctx, c); err != nil {
		return err
	}
	if err := a.Config.Set("server", c.URL); err != nil {
		return err
	}
	if err := a.Config.Set("password", password); err != nil {
		return err
	}
	fmt.Fprintf(out, "%d places, in step with %s\n", len(a.Places()), c.URL)
	return nil
}

func readPassword(in io.Reader) (string, error) {
	if f, ok := in.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		p, err := term.ReadPassword(int(f.Fd()))
		return strings.TrimSpace(string(p)), err
	}
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimSpace(line), nil
}
