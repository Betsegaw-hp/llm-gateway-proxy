package proxy_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Betsegaw-hp/llm-gateway-proxy/proxy"
)

// captureRequest records the last request received by the fake upstream.
type captureRequest struct {
	last *http.Request
}

func (c *captureRequest) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.last = r.Clone(r.Context())
	w.WriteHeader(http.StatusOK)
}

func TestStripPrefix(t *testing.T) {
	cap := &captureRequest{}
	upstream := httptest.NewServer(cap)
	t.Cleanup(upstream.Close)

	h, err := proxy.New(upstream.URL, proxy.Options{
		StripPrefix: "/v1/anthropic",
		Logger:      func(string, ...any) {}, // silence
	})
	if err != nil {
		t.Fatal(err)
	}

	front := httptest.NewServer(h)
	t.Cleanup(front.Close)

	resp, err := front.Client().Post(
		front.URL+"/v1/anthropic/v1/messages",
		"application/json",
		http.NoBody,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d", resp.StatusCode)
	}
	if cap.last == nil {
		t.Fatal("upstream received no request")
	}
	if got := cap.last.URL.Path; got != "/v1/messages" {
		t.Errorf("upstream path = %q, want /v1/messages", got)
	}
}

func TestXForwardedHeadersRemoved(t *testing.T) {
	cap := &captureRequest{}
	upstream := httptest.NewServer(cap)
	t.Cleanup(upstream.Close)

	h, err := proxy.New(upstream.URL, proxy.Options{
		StripPrefix: "/v1/anthropic",
		Logger:      func(string, ...any) {},
	})
	if err != nil {
		t.Fatal(err)
	}

	front := httptest.NewServer(h)
	t.Cleanup(front.Close)

	req, _ := http.NewRequest(http.MethodGet, front.URL+"/v1/anthropic/health", nil)
	req.Header.Set("X-Forwarded-For", "1.2.3.4")
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("Forwarded", "for=1.2.3.4")

	resp, err := front.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	for _, h := range []string{"X-Forwarded-For", "X-Forwarded-Proto", "X-Forwarded-Host", "Forwarded"} {
		if v := cap.last.Header.Get(h); v != "" {
			t.Errorf("upstream received %s: %q, want empty", h, v)
		}
	}
}

func TestHostRewritten(t *testing.T) {
	cap := &captureRequest{}
	upstream := httptest.NewServer(cap)
	t.Cleanup(upstream.Close)

	h, err := proxy.New(upstream.URL, proxy.Options{
		StripPrefix: "/v1/anthropic",
		Logger:      func(string, ...any) {},
	})
	if err != nil {
		t.Fatal(err)
	}

	front := httptest.NewServer(h)
	t.Cleanup(front.Close)

	resp, err := front.Client().Get(front.URL + "/v1/anthropic/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	// cap.last.Host is the Host header as seen by the upstream server.
	upstreamHost := httptest.NewServer(nil).URL
	_ = upstreamHost
	if cap.last.Host == front.Listener.Addr().String() {
		t.Errorf("Host not rewritten: still %q", cap.last.Host)
	}
}
