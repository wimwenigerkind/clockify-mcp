package clockify

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
)

func TestDo(t *testing.T) {
	var gotMethod, gotPath, gotQuery, gotKey, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotQuery = r.Method, r.URL.EscapedPath(), r.URL.RawQuery
		gotKey = r.Header.Get("X-Api-Key")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Write([]byte(`{"id":"t1"}`))
	}))
	defer srv.Close()

	c := New("secret", srv.URL+"/", srv.URL)
	raw, err := c.Do(context.Background(), Request{
		Method: http.MethodPost,
		Path:   Path("workspaces", "w/1", "tags"),
		Query:  url.Values{"name": {"a"}},
		Body:   map[string]string{"name": "a"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"id":"t1"}` {
		t.Errorf("body = %s", raw)
	}
	if gotMethod != http.MethodPost || gotPath != "/workspaces/w%2F1/tags" || gotQuery != "name=a" {
		t.Errorf("request = %s %s?%s", gotMethod, gotPath, gotQuery)
	}
	if gotKey != "secret" {
		t.Errorf("api key = %q", gotKey)
	}
	if gotBody != `{"name":"a"}` {
		t.Errorf("sent body = %s", gotBody)
	}
}

func TestDoEmptyAndError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.Error(w, "nope", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	c := New("k", srv.URL, srv.URL)

	raw, err := c.Do(context.Background(), Request{Method: http.MethodDelete, Path: "/x"})
	if err != nil || raw != nil {
		t.Errorf("empty response = %s, %v", raw, err)
	}

	_, err = c.Do(context.Background(), Request{Path: "/missing"})
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *Error", err)
	}
	if want := "Clockify API error: 404 Not Found - nope\n"; err.Error() != want {
		t.Errorf("err = %q, want %q", err.Error(), want)
	}
}

func TestCurrentUserCachesSuccessOnly(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte(`{"id":"u1","activeWorkspace":"w1"}`))
	}))
	defer srv.Close()
	c := New("k", srv.URL, srv.URL)

	if _, err := c.CurrentUser(context.Background()); err == nil {
		t.Fatal("first call: want error")
	}
	for range 2 {
		u, err := c.CurrentUser(context.Background())
		if err != nil || u.ID != "u1" || u.ActiveWorkspace != "w1" {
			t.Fatalf("user = %+v, %v", u, err)
		}
	}
	if got := calls.Load(); got != 2 {
		t.Errorf("calls = %d, want 2", got)
	}
}
