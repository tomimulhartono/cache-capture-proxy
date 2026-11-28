# cache-capture-proxy

Golang caching reverse proxy using Gin. Responses from the target are captured and served from memory on subsequent requests (`X-Cache: HIT`).

## Run

```sh
go mod tidy
PROXY_TARGET="https://ordera.id/" go run ./cmd/server
```
