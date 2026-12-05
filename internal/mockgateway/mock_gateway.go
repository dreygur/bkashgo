// Package mockgateway stands in for the bKash API in hermetic tests.
//
// It swaps http.DefaultTransport for one test. hooks.DoRequest uses a zero
// value http.Client, which goes through DefaultTransport, so production code
// needs no seam. Tests using it must not call t.Parallel.
package mockgateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
)

// Reply is what the gateway answers. Status 0 means 200. Timeout makes the
// request fail with context.DeadlineExceeded before reaching the server.
type Reply struct {
	Status  int
	Body    string
	Timeout bool
}

// Record is what the gateway saw on the last request.
type Record struct {
	Calls  int
	Host   string
	Path   string
	Header http.Header
	Body   map[string]interface{}
}

// Gateway answers by URL path; Default answers any path not in Routes.
type Gateway struct {
	mu       sync.Mutex
	rec      Record
	routes   map[string]Reply
	fallback Reply
}

// Last returns a copy of what the gateway saw on the last request.
func (g *Gateway) Last() Record {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.rec
}

func (g *Gateway) reply(path string) Reply {
	g.mu.Lock()
	defer g.mu.Unlock()
	if r, ok := g.routes[path]; ok {
		return r
	}
	return g.fallback
}

func (g *Gateway) serve(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request body: %v", err)
		}

		g.mu.Lock()
		g.rec.Calls++
		g.rec.Path = r.URL.Path
		g.rec.Header = r.Header.Clone()
		g.rec.Body = body
		g.mu.Unlock()

		reply := g.reply(r.URL.Path)
		status := reply.Status
		if status == 0 {
			status = http.StatusOK
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		io.WriteString(w, reply.Body)
	}
}

// transport sends every request to the mock server and keeps the original
// host, so tests can assert which gateway was picked.
type transport struct {
	target *url.URL
	base   http.RoundTripper
	gw     *Gateway
}

func (m *transport) RoundTrip(r *http.Request) (*http.Response, error) {
	m.gw.mu.Lock()
	m.gw.rec.Host = r.URL.Host
	m.gw.mu.Unlock()

	if m.gw.reply(r.URL.Path).Timeout {
		m.gw.mu.Lock()
		m.gw.rec.Calls++
		m.gw.rec.Path = r.URL.Path
		m.gw.mu.Unlock()
		return nil, context.DeadlineExceeded
	}

	out := r.Clone(r.Context())
	out.URL.Scheme = m.target.Scheme
	out.URL.Host = m.target.Host
	out.Host = m.target.Host

	return m.base.RoundTrip(out)
}

// StartRoutes installs a gateway that answers each path from routes and any
// other path with fallback, for the length of the test.
func StartRoutes(t *testing.T, routes map[string]Reply, fallback Reply) *Gateway {
	t.Helper()

	gw := &Gateway{routes: routes, fallback: fallback}
	srv := httptest.NewServer(gw.serve(t))

	target, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	orig := http.DefaultTransport
	http.DefaultTransport = &transport{target: target, base: orig, gw: gw}
	t.Cleanup(func() {
		http.DefaultTransport = orig
		srv.Close()
	})

	return gw
}

// Start installs a gateway that answers every request with reply.
func Start(t *testing.T, reply Reply) *Gateway {
	t.Helper()
	return StartRoutes(t, nil, reply)
}

// OK is a 200 reply with body.
func OK(body string) Reply {
	return Reply{Body: body}
}

// AssertEndpoint checks one call went to host and path.
func AssertEndpoint(t *testing.T, rec Record, host, path string) {
	t.Helper()

	if rec.Calls != 1 {
		t.Fatalf("calls = %d, want 1", rec.Calls)
	}
	if rec.Host != host {
		t.Errorf("host = %q, want %q", rec.Host, host)
	}
	if rec.Path != path {
		t.Errorf("path = %q, want %q", rec.Path, path)
	}
}

// AssertAuthorized checks the token and app key headers.
func AssertAuthorized(t *testing.T, rec Record, idToken, appKey string) {
	t.Helper()

	if got := rec.Header.Get("Authorization"); got != "Bearer "+idToken {
		t.Errorf("Authorization = %q", got)
	}
	if got := rec.Header.Get("X-APP-Key"); got != appKey {
		t.Errorf("X-APP-Key = %q", got)
	}
}

// AssertBody checks the request body holds exactly want: v2 rejects unknown
// keys, and a stray amount turns a v1.2 refund status call into a refund.
func AssertBody(t *testing.T, rec Record, want map[string]string) {
	t.Helper()

	for k, v := range want {
		if rec.Body[k] != v {
			t.Errorf("body[%q] = %v, want %q", k, rec.Body[k], v)
		}
	}
	for k := range rec.Body {
		if _, ok := want[k]; !ok {
			t.Errorf("unexpected body key %q = %v", k, rec.Body[k])
		}
	}
}
