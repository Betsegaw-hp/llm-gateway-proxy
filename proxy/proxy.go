// Package proxy provides an http.Handler that reverse-proxies requests to an
// upstream LLM gateway, stripping a configurable path prefix and removing
// X-Forwarded-* headers that cause some gateways to return 404.
package proxy

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// Options configures the reverse proxy handler.
type Options struct {
	// StripPrefix is the URL path prefix to remove before forwarding.
	// Example: "/v1/anthropic"
	StripPrefix string

	// Logger receives one line per request. Defaults to the standard logger.
	// Set to a no-op func to silence logging.
	Logger func(format string, args ...any)
}

// New returns an http.Handler that proxies requests to upstream after stripping
// opts.StripPrefix from the path.
//
// upstream should be the root of the gateway path, e.g.:
//
//	"http://169.254.169.254/gateway/llm/anthropic"
//
// The handler removes X-Forwarded-For (by setting the header map entry to nil,
// not just deleting it — necessary because Go's ReverseProxy re-adds it after
// Director runs), X-Forwarded-Host, X-Forwarded-Proto, and Forwarded.
func New(upstream string, opts Options) (http.Handler, error) {
	u, err := url.Parse(upstream)
	if err != nil {
		return nil, err
	}

	logf := opts.Logger
	if logf == nil {
		logf = log.Printf
	}

	strip := strings.TrimSuffix(opts.StripPrefix, "/")

	rp := httputil.NewSingleHostReverseProxy(u)
	base := rp.Director

	rp.Director = func(r *http.Request) {
		origURI := r.URL.RequestURI()

		// Rewrite path before the base Director prepends upstream.Path.
		r.URL.Path = strings.TrimPrefix(r.URL.Path, strip)
		if r.URL.Path == "" {
			r.URL.Path = "/"
		}
		if r.URL.RawPath != "" {
			r.URL.RawPath = strings.TrimPrefix(r.URL.RawPath, strip)
			if r.URL.RawPath == "" {
				r.URL.RawPath = "/"
			}
		}

		base(r)

		// Some gateways 404 on any X-Forwarded-* header.
		// Setting to nil prevents ReverseProxy from re-adding X-Forwarded-For
		// after Director returns (Del alone is not sufficient).
		r.Header["X-Forwarded-For"] = nil
		r.Header.Del("X-Forwarded-Host")
		r.Header.Del("X-Forwarded-Proto")
		r.Header.Del("Forwarded")

		// Upstream host must match the target, not the incoming request.
		r.Host = u.Host

		logf("%s %s -> %s", r.Method, origURI, r.URL.String())
	}

	return rp, nil
}

// MustNew is like New but panics on error.
func MustNew(upstream string, opts Options) http.Handler {
	h, err := New(upstream, opts)
	if err != nil {
		panic(err)
	}
	return h
}
