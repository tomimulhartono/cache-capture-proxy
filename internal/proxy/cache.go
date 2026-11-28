package proxy

import (
	"net/http"
	"sync"
)

// Entry is a cached upstream response.
type Entry struct {
	Status int
	Header http.Header
	Body   []byte
}

// MaxEntries membatasi jumlah entry agar memori tidak bisa dibanjiri request unik.
const MaxEntries = 1000

// Cache is a concurrency-safe in-memory response cache keyed by URL.
type Cache struct {
	mu      sync.RWMutex
	entries map[string]Entry
}

func NewCache() *Cache {
	return &Cache{entries: make(map[string]Entry)}
}

func (c *Cache) Get(key string) (Entry, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.entries[key]
	return e, ok
}

func (c *Cache) Set(key string, e Entry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.entries[key]; !exists && len(c.entries) >= MaxEntries {
		return
	}
	c.entries[key] = e
}
