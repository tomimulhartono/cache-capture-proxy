<div align="center">

<img src="docs/screenshots/banner.png" alt="cache-capture-proxy" width="100%">

### A caching reverse proxy in Go

The first request is forwarded to the target site and its response is captured.<br>
Every repeat of that URL is served straight from memory, marked with `X-Cache: HIT`.

![Go](https://img.shields.io/badge/Go_1.27-00ADD8?style=flat-square&logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin_1.12-008ECF?style=flat-square&logo=gin&logoColor=white)
![httputil](https://img.shields.io/badge/net%2Fhttp%2Fhttputil-ReverseProxy-00ADD8?style=flat-square)
![Cache](https://img.shields.io/badge/cache-in--memory-f59e0b?style=flat-square)

</div>

---

## ✨ Highlights

- 🔁 **Transparent proxy.** Built on `httputil.ReverseProxy` with `Rewrite`, so the `Host` header matches the target.
- 📸 **Capture while streaming.** A response recorder sends bytes to the client and keeps a copy at the same time, so there is no extra round trip.
- 🏷️ **Visible cache status.** Every response carries `X-Cache: MISS` or `X-Cache: HIT`.
- 🔒 **Never caches private traffic.** Requests with `Authorization` or `Cookie`, and responses with `Set-Cookie`, always go upstream.
- 🧮 **Bounded memory.** Only `200 OK` responses up to **5 MB** are stored, with at most **1,000** entries.
- 🧵 **Concurrency-safe.** The cache is a map guarded by `sync.RWMutex`.

## 🧭 How it works

```mermaid
flowchart TD
    A([GET /path]) --> B{"Cached, and no<br/>Authorization or Cookie?"}
    B -- yes --> C["Replay stored status, headers, body<br/>X-Cache: HIT"]
    B -- no --> D["Forward to PROXY_TARGET<br/>X-Cache: MISS"]
    D --> E["Recorder streams to the client<br/>and keeps a copy"]
    E --> F{"200 OK, up to 5 MB, no Set-Cookie,<br/>public request, cache not full?"}
    F -- yes --> G[(In-memory cache)]
    F -- no --> H[Not stored]
```

## 🚀 Getting started

Requirements: Go 1.27+.

```sh
go mod tidy
PROXY_TARGET="https://ordera.id/" go run ./cmd/server
```

The proxy listens on `:8080`. Without `PROXY_TARGET` it defaults to `https://ordera.id/`.

### See the cache at work

```sh
curl -sI localhost:8080/ | grep X-Cache      # X-Cache: MISS  (fetched from upstream)
curl -sI localhost:8080/ | grep X-Cache      # X-Cache: HIT   (served from memory)
curl -sI -H "Cookie: s=1" localhost:8080/ | grep X-Cache
                                             # X-Cache: MISS  (private, never cached)
```

## ⚙️ Configuration

| Variable / constant | Default | Where |
| --- | --- | --- |
| `PROXY_TARGET` | `https://ordera.id/` | environment |
| Listen address | `:8080` | `cmd/server/main.go` |
| `MaxEntries` | `1000` | `internal/proxy/cache.go` |
| `maxBodySize` | `5 << 20` (5 MB) | `internal/proxy/proxy.go` |

> [!NOTE]
> The cache key is the full request URI and entries never expire. Restart the process to clear it.

## 📁 Project structure

```
cmd/server/main.go           reads PROXY_TARGET, starts Gin on :8080
internal/proxy/
  proxy.go                   reverse proxy, recorder, cache rules
  cache.go                   concurrency-safe in-memory cache
```
