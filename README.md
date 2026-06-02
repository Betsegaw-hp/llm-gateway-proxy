# llm-gateway-proxy

A tiny Go reverse proxy library + standalone binary that forwards requests to
an upstream LLM gateway while stripping a configurable path prefix and removing
`X-Forwarded-*` headers that cause some gateways to return 404.

Originally built for [exe.dev](https://exe.dev) VMs where the gateway lives at
`http://169.254.169.254/gateway/llm/anthropic`.

---

## Library usage

Import the `proxy` package and mount the handler anywhere in your HTTP mux:

```go
import "github.com/Betsegaw-hp/llm-gateway-proxy/proxy"

h, err := proxy.New(
    "http://169.254.169.254/gateway/llm/anthropic",
    proxy.Options{
        StripPrefix: "/v1/anthropic",
    },
)
if err != nil {
    log.Fatal(err)
}

// Standard library
http.Handle("/v1/anthropic/", h)

// chi
r.Handle("/v1/anthropic/*", h)

// gin
r.Any("/v1/anthropic/*path", gin.WrapH(h))
```

### Options

| Field | Type | Default | Description |
|---|---|---|---|
| `StripPrefix` | `string` | `""` | URL prefix removed before forwarding |
| `Logger` | `func(string, ...any)` | `log.Printf` | One line per request. Pass a no-op to silence. |

---

## Standalone binary

### Install

```bash
go install github.com/Betsegaw-hp/llm-gateway-proxy/cmd/llm-gateway-proxy@latest
```

### Environment variables

| Variable | Default | Description |
|---|---|---|
| `LGP_LISTEN` | `:8000` | Listen address |
| `LGP_UPSTREAM` | `http://169.254.169.254/gateway/llm/anthropic` | Upstream gateway |
| `LGP_STRIP_PREFIX` | `/v1/anthropic` | Prefix to strip |

### Run

```bash
llm-gateway-proxy
# or override:
LGP_UPSTREAM=http://my-gateway/llm LGP_STRIP_PREFIX=/ai llm-gateway-proxy
```

---

## systemd (exe.dev quick-start)

```ini
[Unit]
Description=LLM Gateway Proxy
After=network.target

[Service]
User=exedev
ExecStart=/home/exedev/go/bin/llm-gateway-proxy
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

---

## Why nil instead of Del for X-Forwarded-For?

Go's `httputil.ReverseProxy` appends `X-Forwarded-For` **after** `Director`
returns. Calling `r.Header.Del("X-Forwarded-For")` inside Director is undone
before the upstream ever sees the request. Setting
`r.Header["X-Forwarded-For"] = nil` prevents the proxy from writing the header
at all.

---

## opencode config (laptop)

Add to `~/.config/opencode/opencode.jsonc`:

```jsonc
{
  "$schema": "https://opencode.ai/config.json",
  "provider": {
    "exe-claude": {
      "name": "Exe Claude",
      "npm": "@ai-sdk/anthropic",
      "options": {
        "baseURL": "https://<your-vm>.exe.xyz/v1/anthropic/v1",
        "apiKey": "sk-placeholder",
        "headers": { "anthropic-version": "2023-06-01" }
      },
      "models": {
        "claude-opus-4-7":   { "name": "Claude Opus 4.7" },
        "claude-sonnet-4-6": { "name": "Claude Sonnet 4.6" }
      }
    }
  }
}
```

The `apiKey` value is ignored by the gateway (it authenticates by VM identity)
but the field must be present for the SDK.

---

## License

MIT
