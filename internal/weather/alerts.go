package weather

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Alert is one official warning, from the authority's own CAP message.
type Alert struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Severity string `json:"severity"` // minor, moderate, severe, extreme
	From     int64  `json:"from"`
	To       int64  `json:"to"` // 0: not said
	Area     string `json:"area,omitempty"`
	Text     string `json:"text,omitempty"`
	Advice   string `json:"advice,omitempty"`
	Sender   string `json:"sender,omitempty"`
	URL      string `json:"url,omitempty"`
}

var severities = map[string]int{"minor": 1, "moderate": 2, "severe": 3, "extreme": 4}

// maxAlerts bounds how many messages are read for one place.
const maxAlerts = 20

// fetchAlerts asks for the warnings at a point: first their ids in a
// tiny box around it, then each message.
func (c *Client) fetchAlerts(ctx context.Context, lat, lon float64) ([]Alert, error) {
	const d = 0.001
	body, err := c.get(ctx, fmt.Sprintf("%s/alert/area?min_lat=%.3f&max_lat=%.3f&min_lon=%.3f&max_lon=%.3f",
		c.Services.Alerts, lat-d, lat+d, lon-d, lon+d))
	if err != nil {
		return nil, err
	}
	var ids []string
	if err := json.Unmarshal(body, &ids); err != nil {
		return nil, errors.New("the alert server sent something unreadable")
	}
	alerts := []Alert{}
	for i, id := range ids {
		if i == maxAlerts {
			break
		}
		msg, status, err := c.read(ctx, c.Services.Alerts+"/alert/"+url.PathEscape(id))
		if err != nil {
			return nil, err
		}
		if status != http.StatusOK {
			// "No warnings" must not be said when one could not be read.
			return nil, fmt.Errorf("the alert server answered %d", status)
		}
		alert, ok, err := ParseCAP(msg, lat, lon)
		if err != nil {
			return nil, err
		}
		if ok {
			alerts = append(alerts, alert)
		}
	}
	return alerts, nil
}

type capMessage struct {
	Identifier string    `xml:"identifier"`
	Status     string    `xml:"status"`
	MsgType    string    `xml:"msgType"`
	Infos      []capInfo `xml:"info"`
}

type capInfo struct {
	Language    string   `xml:"language"`
	Categories  []string `xml:"category"`
	Event       string   `xml:"event"`
	Urgency     string   `xml:"urgency"`
	Severity    string   `xml:"severity"`
	Effective   string   `xml:"effective"`
	Onset       string   `xml:"onset"`
	Expires     string   `xml:"expires"`
	SenderName  string   `xml:"senderName"`
	Headline    string   `xml:"headline"`
	Description string   `xml:"description"`
	Instruction string   `xml:"instruction"`
	Web         string   `xml:"web"`
	Areas       []struct {
		Desc     string   `xml:"areaDesc"`
		Polygons []string `xml:"polygon"`
	} `xml:"area"`
}

// ParseCAP reads one message (Common Alerting Protocol). ok is false for
// one that is not a weather warning for this point: a test, a
// cancellation, one that is over, or one whose area lies elsewhere.
func ParseCAP(data []byte, lat, lon float64) (alert Alert, ok bool, err error) {
	var m capMessage
	if err := xml.Unmarshal(data, &m); err != nil {
		return alert, false, errors.New("the alert server sent an unreadable warning")
	}
	if m.MsgType == "Cancel" || (m.Status != "" && m.Status != "Actual") || len(m.Infos) == 0 {
		return alert, false, nil
	}
	info := m.Infos[0]
	for _, i := range m.Infos {
		if strings.HasPrefix(strings.ToLower(i.Language), "en") {
			info = i
			break
		}
	}
	weather := len(info.Categories) == 0
	for _, c := range info.Categories {
		weather = weather || c == "Met"
	}
	area, inside := areaOf(info, lat, lon)
	if !weather || info.Urgency == "Past" || !inside {
		return alert, false, nil
	}
	from := capTime(info.Onset)
	if from == 0 {
		from = capTime(info.Effective)
	}
	severity := strings.ToLower(info.Severity)
	if severities[severity] == 0 {
		severity = "minor"
	}
	title := clean(info.Headline)
	if title == "" {
		title = clean(info.Event)
	}
	// The British flood warnings are called by what happened to the message.
	if title == "" || title == "Issue" || title == "Update" {
		title = "Official warning"
	}
	web := clean(info.Web)
	if !strings.HasPrefix(web, "https://") && !strings.HasPrefix(web, "http://") {
		web = ""
	}
	return Alert{ID: clean(m.Identifier), Title: title, Severity: severity, From: from, To: capTime(info.Expires),
		Area: area, Text: clean(info.Description), Advice: clean(info.Instruction), Sender: clean(info.SenderName), URL: web}, true, nil
}

// areaOf names the area the point is in. An area without a polygon is
// given by a code only; the server has matched it already.
func areaOf(info capInfo, lat, lon float64) (string, bool) {
	inside := len(info.Areas) == 0
	name := ""
	for _, a := range info.Areas {
		in := len(a.Polygons) == 0
		for _, p := range a.Polygons {
			in = in || inPolygon(p, lat, lon)
		}
		if in && !inside {
			inside, name = true, clean(a.Desc)
		}
	}
	return name, inside
}

// inPolygon counts how often a ray from the point crosses the outline
// ("lat,lon lat,lon …").
func inPolygon(polygon string, lat, lon float64) bool {
	var ys, xs []float64
	for _, pair := range strings.Fields(polygon) {
		a, b, _ := strings.Cut(pair, ",")
		y, err1 := strconv.ParseFloat(a, 64)
		x, err2 := strconv.ParseFloat(b, 64)
		if err1 != nil || err2 != nil {
			return false
		}
		ys, xs = append(ys, y), append(xs, x)
	}
	in := false
	for i, j := 0, len(ys)-1; i < len(ys); j, i = i, i+1 {
		if (ys[i] > lat) != (ys[j] > lat) && lon < (xs[j]-xs[i])*(lat-ys[i])/(ys[j]-ys[i])+xs[i] {
			in = !in
		}
	}
	return in
}

func capTime(s string) int64 {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return t.Unix()
}

// currentAlerts drops what is over and puts the worst first.
func currentAlerts(all []Alert, now int64) []Alert {
	out := []Alert{}
	seen := map[string]bool{}
	for _, a := range all {
		key := a.Title + "|" + strconv.FormatInt(a.From, 10)
		if (a.To != 0 && a.To <= now) || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, a)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := severities[out[i].Severity], severities[out[j].Severity]
		if a != b {
			return a > b
		}
		return out[i].From < out[j].From
	})
	return out
}
