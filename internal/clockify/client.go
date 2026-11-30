package clockify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Client struct {
	apiKey     string
	apiBase    string
	reportBase string
	http       *http.Client

	mu   sync.Mutex
	user *User
}

func New(apiKey, apiBaseURL, reportsBaseURL string) *Client {
	return &Client{
		apiKey:     apiKey,
		apiBase:    strings.TrimSuffix(apiBaseURL, "/"),
		reportBase: strings.TrimSuffix(reportsBaseURL, "/"),
		http:       &http.Client{Timeout: 60 * time.Second},
	}
}

type API int

const (
	Main API = iota
	Reports
)

type Request struct {
	Method string
	// Path is joined from escaped segments by [Path].
	Path  string
	Query url.Values
	// Body is sent as JSON when it is not nil.
	Body any
	API  API
}

type Error struct {
	Status string
	Body   string
}

func (e *Error) Error() string {
	msg := "Clockify API error: " + e.Status
	if e.Body != "" {
		msg += " - " + e.Body
	}
	return msg
}

// Do sends the request and returns the raw JSON body, nil for an empty one.
func (c *Client) Do(ctx context.Context, r Request) (json.RawMessage, error) {
	base := c.apiBase
	if r.API == Reports {
		base = c.reportBase
	}
	target := base + r.Path
	if len(r.Query) > 0 {
		target += "?" + r.Query.Encode()
	}

	var body io.Reader
	if r.Body != nil {
		b, err := json.Marshal(r.Body)
		if err != nil {
			return nil, fmt.Errorf("encode body: %w", err)
		}
		body = bytes.NewReader(b)
	}

	method := r.Method
	if method == "" {
		method = http.MethodGet
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Api-Key", c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	text, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &Error{Status: resp.Status, Body: string(text)}
	}
	if len(bytes.TrimSpace(text)) == 0 {
		return nil, nil
	}
	if !json.Valid(text) {
		return nil, fmt.Errorf("response is not JSON: %.200s", text)
	}
	return text, nil
}

// Path joins segments into a path with a leading slash, escaping each one so
// an id taken from tool input cannot reach another endpoint.
func Path(segments ...string) string {
	var b strings.Builder
	for _, s := range segments {
		b.WriteByte('/')
		b.WriteString(url.PathEscape(s))
	}
	return b.String()
}

type User struct {
	ID              string `json:"id"`
	ActiveWorkspace string `json:"activeWorkspace"`
}

// CurrentUser returns the user the API key belongs to. A success is cached
// for the lifetime of the server, a failure is not.
func (c *Client) CurrentUser(ctx context.Context) (User, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.user != nil {
		return *c.user, nil
	}
	raw, err := c.Do(ctx, Request{Path: "/user"})
	if err != nil {
		return User{}, err
	}
	var u User
	if err := json.Unmarshal(raw, &u); err != nil {
		return User{}, fmt.Errorf("decode user: %w", err)
	}
	c.user = &u
	return u, nil
}
