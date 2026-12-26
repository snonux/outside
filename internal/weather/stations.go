package weather

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Station is one device that measures the air.
type Station struct {
	ID   string  `json:"id"` // sensors:11332, official:1437
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
	Time int64   `json:"time"`
	Km   float64 `json:"km"` // from the place it was asked for
	// Values are µg/m³ by the key of the pollutant.
	Values map[string]float64 `json:"values,omitempty"`
	// US is the US index, where a map of stations has nothing more.
	US *float64 `json:"us,omitempty"`
}

var stationID = regexp.MustCompile(`^(sensors|official):[0-9]{1,12}$`)

const (
	near       = 2.0  // km within which a device speaks for a place
	around     = 5.0  // km looked at when few are that near
	enough     = 3    // devices, for a middle that means something
	few        = 5    // at most from further away
	wide       = 0.25 // degrees to look for official stations, which are rare
	maxBox     = 1.0  // degrees of a map that is still answered
	oldest     = 3 * 3600
	brokenFine = 999  // what a dust sensor says when it is blocked
	brokenDust = 1999 // the same for PM10
)

// Network is what a station belongs to: a key of Sourced.Air.
func (s Station) Network() string { network, _, _ := strings.Cut(s.ID, ":"); return network }

// away is how many km a station is from a place.
func (s Station) away(lat, lon float64) float64 {
	const degree = 111.2
	return math.Hypot((s.Lat-lat)*degree, (s.Lon-lon)*degree*math.Cos(lat*math.Pi/180))
}

// Direction is where a station lies as seen from a place: N, SW.
func (s Station) Direction(lat, lon float64) string {
	east := (s.Lon - lon) * math.Cos(lat*math.Pi/180)
	return compass(math.Mod(math.Atan2(east, s.Lat-lat)*180/math.Pi+360, 360))
}

// ByDistance puts the nearest first, and says how far each one is.
func ByDistance(stations []Station, lat, lon float64) []Station {
	slices.SortStableFunc(stations, func(a, b Station) int {
		return cmp.Or(cmp.Compare(a.away(lat, lon), b.away(lat, lon)), cmp.Compare(a.ID, b.ID))
	})
	for i := range stations {
		stations[i].Km = round(stations[i].away(lat, lon), 1)
	}
	return stations
}

// nearby are the stations a report needs: the device chosen first, then
// those of the network around the place, by distance.
func (c *Client) nearby(ctx context.Context, lat, lon float64, src Sources) ([]Station, error) {
	if src.Station != "" {
		if s, err := c.Station(ctx, src.Station); err == nil {
			return ByDistance([]Station{s}, lat, lon), nil
		}
	}
	switch src.Air {
	case "sensors":
		stations, err := c.sensors(ctx, fmt.Sprintf("filter/area=%.2f,%.2f,%.0f&type=%s", lat, lon, around, sensorTypes))
		return pick(ByDistance(stations, lat, lon)), err
	case "official":
		return c.officialNear(ctx, lat, lon)
	}
	return nil, nil
}

// pick leaves the devices that speak for a place: those near, or when
// they are too few, some from further away.
func pick(stations []Station) []Station {
	n := 0
	for n < len(stations) && stations[n].Km <= near {
		n++
	}
	if n < enough {
		n = min(few, len(stations))
	}
	return stations[:n]
}

// Box is a part of the map: south, west, north, east.
type Box [4]float64

// ParseBox reads "42.60,23.20,42.80,23.50".
func ParseBox(s string) (Box, bool) {
	var b Box
	parts := strings.Split(s, ",")
	if len(parts) != 4 {
		return b, false
	}
	for i, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return b, false
		}
		b[i] = v
	}
	return b, ValidCoords(b[0], b[1]) && ValidCoords(b[2], b[3]) && b[0] < b[2] && b[1] < b[3]
}

// Stations are the devices of a network on a part of the map. What is
// sent is rounded outwards: where exactly somebody looks is nobody's
// business.
func (c *Client) Stations(ctx context.Context, network string, b Box) ([]Station, error) {
	if b[2]-b[0] > maxBox || b[3]-b[1] > 2*maxBox {
		return nil, errors.New("that is too much of the map, come closer")
	}
	b = Box{math.Floor(b[0]*100) / 100, math.Floor(b[1]*100) / 100, math.Ceil(b[2]*100) / 100, math.Ceil(b[3]*100) / 100}
	switch network {
	case "sensors":
		return c.sensors(ctx, fmt.Sprintf("filter/box=%.2f,%.2f,%.2f,%.2f&type=%s", b[0], b[1], b[2], b[3], sensorTypes))
	case "official":
		return c.official(ctx, b)
	}
	return nil, errors.New("there is no such network")
}

// Station is one device by its id, with all it measures.
func (c *Client) Station(ctx context.Context, id string) (Station, error) {
	network, number, _ := strings.Cut(id, ":")
	if !stationID.MatchString(id) {
		return Station{}, errors.New("there is no such device")
	}
	if network == "official" {
		return c.officialFeed(ctx, number)
	}
	stations, err := c.sensors(ctx, "sensor/"+number+"/")
	if err != nil {
		return Station{}, err
	}
	if len(stations) == 0 {
		return Station{}, errors.New("the device does not report right now")
	}
	return stations[0], nil
}

// --- Sensor.Community ---

// sensorRecord is what a sensor sent once in the last five minutes.
type sensorRecord struct {
	Time   string `json:"timestamp"`
	Sensor struct {
		ID int64 `json:"id"`
	} `json:"sensor"`
	Location struct {
		Lat    string `json:"latitude"`
		Lon    string `json:"longitude"`
		Indoor int    `json:"indoor"`
	} `json:"location"`
	Values []struct {
		Type  string `json:"value_type"`
		Value any    `json:"value"` // a string, but not for every type
	} `json:"sensordatavalues"`
}

func (c *Client) sensors(ctx context.Context, what string) ([]Station, error) {
	body, err := c.get(ctx, c.Services.Sensors+"/airrohr/v1/"+what)
	if err != nil {
		return nil, measured(err)
	}
	return parseSensors(body)
}

// measured is an error of the client in the words for measurements.
func measured(err error) error {
	return errors.New(strings.Replace(err.Error(), "the weather service", "the service with the measurements", 1))
}

// parseSensors makes one station of each sensor, with the latest it
// sent. Indoor ones and values that only say "broken" are left out.
func parseSensors(body []byte) ([]Station, error) {
	var records []sensorRecord
	if json.Unmarshal(body, &records) != nil {
		return nil, errors.New("the service with the measurements sent something unreadable")
	}
	latest := map[int64]Station{}
	for _, r := range records {
		lat, err1 := strconv.ParseFloat(r.Location.Lat, 64)
		lon, err2 := strconv.ParseFloat(r.Location.Lon, 64)
		at, err3 := time.Parse(time.DateTime, r.Time)
		if errors.Join(err1, err2, err3) != nil || r.Location.Indoor != 0 || !ValidCoords(lat, lon) {
			continue
		}
		s := Station{ID: fmt.Sprintf("sensors:%d", r.Sensor.ID), Name: fmt.Sprintf("Sensor %d", r.Sensor.ID),
			Lat: lat, Lon: lon, Time: at.Unix(), Values: map[string]float64{}}
		for _, v := range r.Values {
			n, err := strconv.ParseFloat(fmt.Sprint(v.Value), 64)
			switch {
			case err != nil || !(n > 0):
			case v.Type == "P2" && n < brokenFine:
				s.Values["pm2_5"] = n
			case v.Type == "P1" && n < brokenDust:
				s.Values["pm10"] = n
			}
		}
		if old, ok := latest[r.Sensor.ID]; len(s.Values) > 0 && (!ok || old.Time < s.Time) {
			latest[r.Sensor.ID] = s
		}
	}
	out := []Station{}
	for _, s := range latest {
		out = append(out, s)
	}
	slices.SortFunc(out, func(a, b Station) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

// --- the World Air Quality Index, aqicn.org ---

// waqi asks it. Its answer says itself whether it went well, and why not.
func (c *Client) waqi(ctx context.Context, path string, into any) error {
	if c.Services.Token == "" {
		return errors.New("the official stations need a token, see the settings")
	}
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	body, err := c.get(ctx, c.Services.Official+path+sep+"token="+url.QueryEscape(c.Services.Token))
	if err != nil {
		return measured(err)
	}
	var answer struct {
		Status string          `json:"status"`
		Data   json.RawMessage `json:"data"`
	}
	if json.Unmarshal(body, &answer) != nil {
		return errors.New("the service with the measurements sent something unreadable")
	}
	if answer.Status != "ok" {
		var why string
		_ = json.Unmarshal(answer.Data, &why)
		return fmt.Errorf("the official stations cannot be asked: %s", cmp.Or(clip(why), "no"))
	}
	if json.Unmarshal(answer.Data, into) != nil {
		return errors.New("the service with the measurements sent something unreadable")
	}
	return nil
}

func (c *Client) official(ctx context.Context, b Box) ([]Station, error) {
	var rows []json.RawMessage
	if err := c.waqi(ctx, fmt.Sprintf("/v2/map/bounds?latlng=%.2f,%.2f,%.2f,%.2f", b[0], b[1], b[2], b[3]), &rows); err != nil {
		return nil, err
	}
	return parseOfficial(rows), nil
}

// parseOfficial reads the stations of a map: only their US index. A
// number below zero is a citizen's sensor, which are a source of their
// own; "-" is a station that is silent.
func parseOfficial(rows []json.RawMessage) []Station {
	out := []Station{}
	for _, row := range rows {
		var r struct {
			ID      int64           `json:"uid"`
			Lat     float64         `json:"lat"`
			Lon     float64         `json:"lon"`
			AQI     json.RawMessage `json:"aqi"`
			Station struct {
				Name string    `json:"name"`
				Time time.Time `json:"time"`
			} `json:"station"`
		}
		if json.Unmarshal(row, &r) != nil || r.ID <= 0 || !ValidCoords(r.Lat, r.Lon) {
			continue
		}
		aqi, err := strconv.ParseFloat(strings.Trim(string(r.AQI), `"`), 64)
		if err != nil {
			continue
		}
		out = append(out, Station{ID: fmt.Sprintf("official:%d", r.ID), Name: clip(r.Station.Name), Lat: r.Lat, Lon: r.Lon, Time: r.Station.Time.Unix(), US: &aqi})
	}
	return out
}

// officialNear asks the nearest stations one by one, because only then
// they say what they measure.
func (c *Client) officialNear(ctx context.Context, lat, lon float64) ([]Station, error) {
	all, err := c.official(ctx, Box{lat - wide, lon - wide, lat + wide, lon + wide})
	if err != nil {
		return nil, err
	}
	all = ByDistance(all, lat, lon)
	all = all[:min(few, len(all))]
	full, errs := make([]Station, len(all)), make([]error, len(all))
	var wg sync.WaitGroup
	for i, s := range all {
		wg.Go(func() { full[i], errs[i] = c.officialFeed(ctx, strings.TrimPrefix(s.ID, "official:")) })
	}
	wg.Wait()
	out := []Station{}
	for i, s := range full {
		if errs[i] == nil {
			out = append(out, s)
		}
	}
	return pick(ByDistance(out, lat, lon)), nil
}

func (c *Client) officialFeed(ctx context.Context, number string) (Station, error) {
	var data json.RawMessage
	if err := c.waqi(ctx, "/feed/@"+number+"/", &data); err != nil {
		return Station{}, err
	}
	return parseFeed(data)
}

// parseFeed reads one station. It gives each pollutant as an index of
// its own; the concentration is read back from the table of the index.
func parseFeed(data []byte) (Station, error) {
	var d struct {
		ID   int64 `json:"idx"`
		City struct {
			Name string    `json:"name"`
			Geo  []float64 `json:"geo"`
		} `json:"city"`
		Time struct {
			ISO time.Time `json:"iso"`
		} `json:"time"`
		Parts map[string]struct {
			V float64 `json:"v"`
		} `json:"iaqi"`
	}
	if json.Unmarshal(data, &d) != nil || len(d.City.Geo) != 2 || !ValidCoords(d.City.Geo[0], d.City.Geo[1]) {
		return Station{}, errors.New("the service with the measurements sent something unreadable")
	}
	s := Station{ID: fmt.Sprintf("official:%d", d.ID), Name: clip(d.City.Name), Lat: d.City.Geo[0], Lon: d.City.Geo[1],
		Time: d.Time.ISO.Unix(), Values: map[string]float64{}}
	for name, part := range waqiParts {
		if v, ok := d.Parts[name]; ok && v.V >= 0 {
			s.Values[part.Key] = round(between(waqiPoints, part.From, v.V), 1)
		}
	}
	if len(s.Values) == 0 {
		return Station{}, errors.New("the device does not report right now")
	}
	return s, nil
}
