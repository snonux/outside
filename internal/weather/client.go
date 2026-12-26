package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Services are the addresses of the services asked. All are free, need
// no key (but for Official) and can be self-hosted or replaced, so each is a setting.
type Services struct {
	Forecast string
	Air      string
	Search   string
	Address  string
	Alerts   string
	Sensors  string // Sensor.Community
	Official string // the World Air Quality Index
	// Token is one's own for Official; without one it cannot be asked.
	Token string
}

// DefaultServices are Open-Meteo, KDE's public alert server, and
// OpenStreetMap's Nominatim for addresses.
var DefaultServices = Services{
	Forecast: "https://api.open-meteo.com",
	Air:      "https://air-quality-api.open-meteo.com",
	Search:   "https://geocoding-api.open-meteo.com",
	Address:  "https://nominatim.openstreetmap.org",
	Alerts:   "https://alerts.kde.org",
	Sensors:  "https://data.sensor.community",
	Official: "https://api.waqi.info",
}

// WithDefaults fills what is not set.
func (s Services) WithDefaults() Services {
	set := func(p *string, def string) {
		if *p = strings.TrimRight(strings.TrimSpace(*p), "/"); *p == "" {
			*p = def
		}
	}
	set(&s.Forecast, DefaultServices.Forecast)
	set(&s.Air, DefaultServices.Air)
	set(&s.Search, DefaultServices.Search)
	set(&s.Address, DefaultServices.Address)
	set(&s.Alerts, DefaultServices.Alerts)
	set(&s.Sensors, DefaultServices.Sensors)
	set(&s.Official, DefaultServices.Official)
	return s
}

// UserAgent tells the services who asks, which some of them demand.
const UserAgent = "outside (https://github.com/snonux/outside)"

// Client asks the services.
type Client struct {
	HTTP     *http.Client
	Services Services
}

// Sources are the ones chosen for a place; empty is the default.
type Sources struct {
	Model   string `json:"model,omitempty"`   // a key of Sourced.Models
	Air     string `json:"air,omitempty"`     // a key of Sourced.Air
	Station string `json:"station,omitempty"` // one device, whatever Air says
}

// Known has the defaults and what is not known left out, so that two
// ways of saying the same are equal.
func (s Sources) Known() Sources {
	known := func(list []Choice, key string) string {
		if c := choice(list, key); c.Key != list[0].Key {
			return c.Key
		}
		return ""
	}
	s.Model, s.Air = known(Sourced.Models, s.Model), known(Sourced.Air, s.Air)
	if !stationID.MatchString(s.Station) {
		s.Station = ""
	}
	return s
}

// NewClient makes a client; empty addresses are the default ones.
func NewClient(s Services) *Client {
	return &Client{HTTP: &http.Client{Timeout: 15 * time.Second}, Services: s.WithDefaults()}
}

// Raw is one fetch of a place, as the services sent it. It is what the
// clients keep on disk: a report is made from it afresh each time, so a
// change of units or an hour gone by needs no network.
type Raw struct {
	Fetched  int64           `json:"fetched"`
	Forecast json.RawMessage `json:"forecast"`
	Air      json.RawMessage `json:"air,omitempty"`
	Alerts   []Alert         `json:"alerts,omitempty"`
	AlertsOK bool            `json:"alerts_ok"`
	// Sources are those the rest is from; Stations the devices nearby,
	// when one of the sources measures, and StationsFail why there are
	// none.
	Sources      Sources   `json:"sources,omitzero"`
	Stations     []Station `json:"stations,omitempty"`
	StationsFail string    `json:"stations_fail,omitempty"`
}

const (
	currentVars = "temperature_2m,apparent_temperature,relative_humidity_2m,precipitation,weather_code,cloud_cover,pressure_msl,wind_speed_10m,wind_direction_10m,wind_gusts_10m,is_day"
	hourlyVars  = "temperature_2m,apparent_temperature,relative_humidity_2m,dew_point_2m,precipitation_probability,precipitation,snowfall,weather_code,cloud_cover,pressure_msl,visibility,wind_speed_10m,wind_direction_10m,wind_gusts_10m,uv_index,is_day"
	dailyVars   = "weather_code,temperature_2m_max,temperature_2m_min,precipitation_sum,snowfall_sum,precipitation_probability_max,wind_speed_10m_max,wind_gusts_10m_max,uv_index_max,sunrise,sunset"
	airVars     = "european_aqi,european_aqi_pm2_5,european_aqi_pm10,european_aqi_nitrogen_dioxide,european_aqi_ozone,european_aqi_sulphur_dioxide,us_aqi,us_aqi_pm2_5,us_aqi_pm10,us_aqi_nitrogen_dioxide,us_aqi_ozone,us_aqi_sulphur_dioxide,pm2_5,pm10,nitrogen_dioxide,ozone,sulphur_dioxide,alder_pollen,birch_pollen,grass_pollen,mugwort_pollen,olive_pollen,ragweed_pollen"
)

// where is the part both requests share. Two decimals are about a
// kilometre: finer than any of the models, and no more of where somebody
// is than the service needs. Unix times, because the local ones the
// service offers ignore a change of the clocks within the forecast.
func where(lat, lon float64) string {
	return fmt.Sprintf("latitude=%.2f&longitude=%.2f&timezone=auto&timeformat=unixtime", lat, lon)
}

// Fetch asks for everything about a place. Only the forecast is needed:
// without the air, the measurements or the warnings the report says that
// they are missing.
func (c *Client) Fetch(ctx context.Context, lat, lon float64, now time.Time, src Sources) (*Raw, error) {
	raw := &Raw{Fetched: now.Unix(), Sources: src.Known()}
	var wg sync.WaitGroup
	wg.Go(func() {
		if air, err := c.air(ctx, lat, lon, choice(Sourced.Air, raw.Sources.Air).Domain); err == nil {
			raw.Air = air
		}
	})
	wg.Go(func() {
		alerts, err := c.fetchAlerts(ctx, lat, lon)
		raw.Alerts, raw.AlertsOK = alerts, err == nil
	})
	wg.Go(func() {
		stations, err := c.nearby(ctx, lat, lon, raw.Sources)
		if raw.Stations = stations; err != nil {
			raw.StationsFail = err.Error()
		}
	})
	forecast, err := c.forecast(ctx, lat, lon, choice(Sourced.Models, raw.Sources.Model).ID)
	wg.Wait()
	if err != nil {
		return nil, err
	}
	raw.Forecast = forecast
	return raw, nil
}

func (c *Client) forecast(ctx context.Context, lat, lon float64, model string) (json.RawMessage, error) {
	return c.filled(ctx, c.Services.Forecast+"/v1/forecast?"+where(lat, lon)+
		"&past_days=1&forecast_days=10&current="+currentVars+"&hourly="+hourlyVars+"&daily="+dailyVars+
		"&minutely_15=precipitation&forecast_minutely_15=9", "&models=", model)
}

func (c *Client) air(ctx context.Context, lat, lon float64, domain string) (json.RawMessage, error) {
	return c.filled(ctx, c.Services.Air+"/v1/air-quality?"+where(lat, lon)+"&forecast_days=5&hourly="+airVars, "&domains=", domain)
}

// filled asks one model and closes its gaps with the automatic choice:
// hardly any has everything (UV, the chance of rain, pollen, ten days),
// and a gap would look like a zero.
func (c *Client) filled(ctx context.Context, address, param, model string) (json.RawMessage, error) {
	if model == "" {
		return c.get(ctx, address)
	}
	var auto json.RawMessage
	var autoErr error
	var wg sync.WaitGroup
	wg.Go(func() { auto, autoErr = c.get(ctx, address) })
	chosen, err := c.get(ctx, address+param+model)
	wg.Wait()
	if err = errors.Join(err, autoErr); err != nil {
		return nil, errors.New(strings.Split(err.Error(), "\n")[0])
	}
	return fill(chosen, auto)
}

// get reads JSON and turns the service's refusal into a sentence.
func (c *Client) get(ctx context.Context, address string) (json.RawMessage, error) {
	body, status, err := c.read(ctx, address)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		var refusal struct {
			Reason string `json:"reason"`
		}
		if json.Unmarshal(body, &refusal) == nil && refusal.Reason != "" {
			return nil, fmt.Errorf("the weather service says: %s", clean(refusal.Reason))
		}
		if status == http.StatusTooManyRequests {
			return nil, errors.New("the weather service says: too many requests, try later")
		}
		return nil, fmt.Errorf("the weather service answered %d", status)
	}
	if !json.Valid(body) {
		return nil, errors.New("the weather service sent something unreadable")
	}
	return body, nil
}

func (c *Client) read(ctx context.Context, address string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, 0, errors.New("the address of the weather service is not valid")
	}
	req.Header.Set("User-Agent", UserAgent)
	res, err := c.HTTP.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) && ue.Timeout() {
			return nil, 0, errors.New("the weather service did not answer in time")
		}
		return nil, 0, errors.New("the weather service cannot be reached")
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, 0, errors.New("the answer of the weather service broke off")
	}
	return body, res.StatusCode, nil
}

// Found is one result of a search for a place.
type Found struct {
	Name    string  `json:"name"`
	Region  string  `json:"region"`
	Country string  `json:"country"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
}

// Search finds places by name. Coordinates ("42.7, 23.3") are taken as
// they are, for the hut that has no name.
func (c *Client) Search(ctx context.Context, query string) ([]Found, error) {
	query = strings.TrimSpace(query)
	if lat, lon, ok := ParseCoords(query); ok {
		return []Found{{Name: fmt.Sprintf("%.2f, %.2f", lat, lon), Lat: lat, Lon: lon}}, nil
	}
	if len([]rune(query)) < 2 {
		return nil, nil
	}
	body, err := c.get(ctx, c.Services.Search+"/v1/search?count=8&language=en&format=json&name="+url.QueryEscape(query))
	if err != nil {
		return nil, err
	}
	var answer struct {
		Results []struct {
			Name    string  `json:"name"`
			Admin1  string  `json:"admin1"`
			Country string  `json:"country"`
			Lat     float64 `json:"latitude"`
			Lon     float64 `json:"longitude"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return nil, errors.New("the place search sent something unreadable")
	}
	found := []Found{}
	for _, r := range answer.Results {
		region := clean(r.Admin1)
		if region == r.Name {
			region = "" // "Berlin, Berlin" says nothing twice
		}
		found = append(found, Found{clean(r.Name), region, clean(r.Country), r.Lat, r.Lon})
	}
	return found, nil
}

// ParseCoords reads "lat, lon".
func ParseCoords(s string) (lat, lon float64, ok bool) {
	a, b, cut := strings.Cut(s, ",")
	if !cut {
		return 0, 0, false
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(a)), &lat); err != nil {
		return 0, 0, false
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(b)), &lon); err != nil {
		return 0, 0, false
	}
	return lat, lon, ValidCoords(lat, lon)
}

// ValidCoords says whether a point is on this planet.
func ValidCoords(lat, lon float64) bool {
	return lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}

// clean takes control characters out of text from a service: it ends up
// in a terminal, where an escape sequence would be an instruction.
func clean(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if r < 0x20 || (r >= 0x7f && r < 0xa0) || (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
			return -1
		}
		return r
	}, s))
}
