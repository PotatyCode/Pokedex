package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}
type Cache struct {
	mu       sync.Mutex
	contents map[string]cacheEntry
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		contents: make(map[string]cacheEntry),
	}
	go func(interval time.Duration) {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			c.mu.Lock()
			defer c.mu.Unlock()
			now := time.Now()
			for key, entry := range c.contents {
				if now.Sub(entry.createdAt) > interval {
					delete(c.contents, key)
				}
			}
		}
	}(interval)
	return c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.contents[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, exists := c.contents[key]
	if !exists {
		return nil, false
	}
	return entry.val, true
}
