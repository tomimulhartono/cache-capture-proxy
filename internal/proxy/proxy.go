package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/gin-gonic/gin"
)

// maxBodySize adalah ukuran maksimum respons yang boleh disimpan di cache.
const maxBodySize = 5 << 20

type Proxy struct {
	target  *url.URL
	reverse *httputil.ReverseProxy
	cache   *Cache
}

func New(target *url.URL, cache *Cache) *Proxy {
	return &Proxy{
		target: target,
		reverse: &httputil.ReverseProxy{
			Rewrite: func(r *httputil.ProxyRequest) {
				r.SetURL(target)
				r.Out.Host = target.Host
			},
		},
		cache: cache,
	}
}

func (p *Proxy) Handle(c *gin.Context) {
	key := c.Request.URL.RequestURI()

	// Menampilkan cache jika tersedia
	if e, ok := p.cache.Get(key); ok && c.Request.Header.Get("Authorization") == "" && c.Request.Header.Get("Cookie") == "" {
		for k, v := range e.Header {
			c.Writer.Header()[k] = v
		}
		c.Header("X-Cache", "HIT")
		c.Status(e.Status)
		_, _ = c.Writer.Write(e.Body)
		return
	}

	// Mengambil data dari server tujuan sambil menangkap respons
	rec := &recorder{ResponseWriter: c.Writer, status: http.StatusOK}
	c.Header("X-Cache", "MISS")
	p.reverse.ServeHTTP(rec, c.Request)

	// Menyimpan respons sukses didalam cache
	private := c.Request.Header.Get("Authorization") != "" || c.Request.Header.Get("Cookie") != ""
	if !private && rec.status == http.StatusOK && !rec.overflow && rec.Header().Get("Set-Cookie") == "" {
		p.cache.Set(key, Entry{
			Status: rec.status,
			Header: rec.Header().Clone(),
			Body:   rec.body,
		})
	}
}

// recorder meneruskan respons ke client sekaligus menyimpan salinannya.
type recorder struct {
	http.ResponseWriter
	status   int
	body     []byte
	overflow bool
}

func (r *recorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *recorder) Write(b []byte) (int, error) {
	if !r.overflow {
		if len(r.body)+len(b) > maxBodySize {
			r.overflow = true
			r.body = nil
		} else {
			r.body = append(r.body, b...)
		}
	}
	return r.ResponseWriter.Write(b)
}
