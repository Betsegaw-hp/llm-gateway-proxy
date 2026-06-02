// Command llm-gateway-proxy is a standalone reverse proxy that forwards
// requests from a public path prefix to an upstream LLM gateway.
//
// Configuration via environment variables:
//
//	LGP_LISTEN        listen address (default ":8000")
//	LGP_UPSTREAM      upstream gateway URL (default "http://169.254.169.254/gateway/llm/anthropic")
//	LGP_STRIP_PREFIX  path prefix to strip (default "/v1/anthropic")
package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/Betsegaw-hp/llm-gateway-proxy/proxy"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	listen := env("LGP_LISTEN", ":8000")
	upstream := env("LGP_UPSTREAM", "http://169.254.169.254/gateway/llm/anthropic")
	strip := env("LGP_STRIP_PREFIX", "/v1/anthropic")

	h, err := proxy.New(upstream, proxy.Options{StripPrefix: strip})
	if err != nil {
		log.Fatalf("proxy.New: %v", err)
	}

	// Mount under the strip prefix (with trailing slash to catch all sub-paths).
	mount := strings.TrimSuffix(strip, "/") + "/"
	http.Handle(mount, h)

	log.Printf("llm-gateway-proxy listening on %s  strip=%s -> %s", listen, strip, upstream)
	log.Fatal(http.ListenAndServe(listen, nil))
}
