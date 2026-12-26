package weather

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"strconv"
	"strings"
)

// maxText is how many characters of a name are kept: at most 200 bytes
// in any script, which is what a list of places accepts.
const maxText = 50

// osmPlace is one answer of Nominatim (format=jsonv2, addressdetails=1).
type osmPlace struct {
	Name    string            `json:"name"`
	Lat     string            `json:"lat"`
	Lon     string            `json:"lon"`
	Display string            `json:"display_name"`
	Address map[string]string `json:"address"`
}

// Addresses finds what Search does not know: streets, houses and
// districts. It asks OpenStreetMap, whose rules allow no search as one
// types (https://operations.osmfoundation.org/policies/nominatim/), and
// what is typed may be somebody's home: so clients call it only when a
// person asks for it.
func (c *Client) Addresses(ctx context.Context, query string) ([]Found, error) {
	query = strings.TrimSpace(query)
	if len([]rune(query)) < 3 {
		return nil, nil
	}
	body, err := c.get(ctx, c.Services.Address+"/search?format=jsonv2&addressdetails=1&limit=8&accept-language=en&q="+url.QueryEscape(query))
	if err != nil {
		return nil, errors.New(strings.Replace(err.Error(), "weather service", "address search", 1))
	}
	var answer []osmPlace
	if err := json.Unmarshal(body, &answer); err != nil {
		return nil, errors.New("the address search sent something unreadable")
	}
	found := []Found{}
	seen := map[Found]bool{}
	for _, p := range answer {
		if f, ok := p.found(); ok && !seen[f] {
			seen[f] = true // the parts of one street, for example
			found = append(found, f)
		}
	}
	return found, nil
}

// found is the answer as a place. Its position is rounded to about a
// kilometre here already: the list of places goes to the server, and
// nothing needs to know the house.
func (p osmPlace) found() (Found, bool) {
	lat, err1 := strconv.ParseFloat(p.Lat, 64)
	lon, err2 := strconv.ParseFloat(p.Lon, 64)
	if err1 != nil || err2 != nil || !ValidCoords(lat, lon) {
		return Found{}, false
	}
	first := func(keys ...string) string {
		for _, k := range keys {
			if s := clip(p.Address[k]); s != "" {
				return s
			}
		}
		return ""
	}
	name := clip(p.Name)
	if name == "" { // a house: its street and number
		name = clip(first("road", "pedestrian", "square") + " " + first("house_number"))
	}
	if name == "" {
		start, _, _ := strings.Cut(p.Display, ",")
		name = clip(start)
	}
	region := []string{}
	for _, s := range []string{first("suburb", "city_district", "quarter", "neighbourhood"), first("city", "town", "village", "municipality", "county", "state")} {
		if s != "" && s != name && (len(region) == 0 || region[0] != s) {
			region = append(region, s)
		}
	}
	round := func(v float64) float64 { return math.Round(v*100)/100 + 0 }
	return Found{name, clip(strings.Join(region, ", ")), first("country"), round(lat), round(lon)}, name != ""
}

func clip(s string) string {
	s = strings.ReplaceAll(clean(s), "\n", " ")
	if r := []rune(s); len(r) > maxText {
		s = strings.TrimSpace(string(r[:maxText]))
	}
	return s
}
