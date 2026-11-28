package proxy

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
)

func newTestProxy(t *testing.T, h http.HandlerFunc) (*gin.Engine, *atomic.Int32) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	var hits atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		h(w, r)
	}))
	t.Cleanup(upstream.Close)
	u, _ := url.Parse(upstream.URL)
	r := gin.New()
	r.GET("/*path", New(u, NewCache()).Handle)
	return r, &hits
}

func get(r http.Handler, path string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestCachesPublicResponse(t *testing.T) {
	r, hits := newTestProxy(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("hello")) })
	get(r, "/a", nil)
	w := get(r, "/a", nil)
	if w.Header().Get("X-Cache") != "HIT" || w.Body.String() != "hello" || hits.Load() != 1 {
		t.Fatalf("want cached HIT, got %q %q hits=%d", w.Header().Get("X-Cache"), w.Body.String(), hits.Load())
	}
}

func TestDoesNotCacheUpstreamPrivateOrNoStore(t *testing.T) {
	for _, cc := range []string{"private", "no-store", "no-cache", "max-age=0, private"} {
		r, hits := newTestProxy(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Cache-Control", cc)
			_, _ = w.Write([]byte("secret"))
		})
		get(r, "/me", nil)
		if w := get(r, "/me", nil); w.Header().Get("X-Cache") == "HIT" || hits.Load() != 2 {
			t.Fatalf("Cache-Control %q must not be cached (hits=%d)", cc, hits.Load())
		}
	}
}

func TestDoesNotCacheWhenResponseVariesOnUnkeyedHeader(t *testing.T) {
	r, hits := newTestProxy(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Vary", "Accept-Language")
		_, _ = w.Write([]byte(req.Header.Get("Accept-Language")))
	})
	get(r, "/v", map[string]string{"Accept-Language": "id"})
	w := get(r, "/v", map[string]string{"Accept-Language": "en"})
	if w.Body.String() != "en" || hits.Load() != 2 {
		t.Fatalf("served another variant: %q hits=%d", w.Body.String(), hits.Load())
	}
}

func TestCacheKeySeparatesAcceptEncoding(t *testing.T) {
	r, hits := newTestProxy(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Vary", "Accept-Encoding")
		_, _ = w.Write([]byte("enc=" + req.Header.Get("Accept-Encoding")))
	})
	get(r, "/e", map[string]string{"Accept-Encoding": "gzip"})
	w := get(r, "/e", map[string]string{"Accept-Encoding": "identity"})
	if w.Body.String() != "enc=identity" || hits.Load() != 2 {
		t.Fatalf("gzip variant leaked to identity client: %q", w.Body.String())
	}
}

func TestDoesNotServeCacheToCredentialedRequest(t *testing.T) {
	r, hits := newTestProxy(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("x")) })
	get(r, "/c", nil)
	if w := get(r, "/c", map[string]string{"Cookie": "s=1"}); w.Header().Get("X-Cache") == "HIT" || hits.Load() != 2 {
		t.Fatal("credentialed request must bypass cache")
	}
}

func TestCacheIsBounded(t *testing.T) {
	c := NewCache()
	for i := 0; i < MaxEntries+10; i++ {
		c.Set(string(rune(i)), Entry{})
	}
	if n := len(c.entries); n > MaxEntries {
		t.Fatalf("cache grew to %d", n)
	}
}
