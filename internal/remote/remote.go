// Package remote talks to an Outside server (docs/API.md). The clients
// need it for one thing only: the list of places.
package remote

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"git.buetow.org/outside/internal/places"
)

// Header carries the password. It is not Authorization: that one belongs
// to a proxy in front of the server.
const Header = "X-Outside-Password"

// ErrPassword says that the server does not take the password.
var ErrPassword = errors.New("the server does not accept the password")

// Client is a server's address and its password.
type Client struct {
	URL      string
	Password string
	HTTP     *http.Client
}

// New checks the address; without a scheme it is https.
func New(address, password string) (*Client, error) {
	address = strings.TrimRight(strings.TrimSpace(address), "/")
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, errors.New("that is not a server address")
	}
	return &Client{address, password, &http.Client{Timeout: 10 * time.Second}}, nil
}

// Sync sends the list and returns what the server has made of both.
func (c *Client) Sync(ctx context.Context, list []places.Place) ([]places.Place, error) {
	body, err := json.Marshal(places.List{All: list})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/api/sync", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(Header, c.Password)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, errors.New("the server cannot be reached")
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, errors.New("the server's answer broke off")
	}
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return nil, ErrPassword
	default:
		var refusal struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(data, &refusal) == nil && refusal.Error != "" {
			return nil, errors.New(refusal.Error)
		}
		return nil, fmt.Errorf("the server answered %d", res.StatusCode)
	}
	var answer *places.List
	if err := json.Unmarshal(data, &answer); err != nil || answer == nil || answer.All == nil {
		return nil, errors.New("that is not an Outside server")
	}
	for _, p := range answer.All {
		if !p.Valid() {
			return nil, errors.New("the server sent an unusable place")
		}
	}
	return answer.All, nil
}
