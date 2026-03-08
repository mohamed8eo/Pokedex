package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type cache struct {
	mu       sync.Mutex
	store    map[string]cacheEntry
	interval time.Duration
}

func NewCache(interval time.Duration) *cache {
	c := &cache{
		store:    make(map[string]cacheEntry),
		interval: interval,
	}
	go c.reapLoop()
	return c
}

func (c *cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.store[key] = cacheEntry{
		createdAt: time.Now(),
		val:       value,
	}
}

func (c *cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	data, ok := c.store[key]
	if !ok {
		return nil, false
	}

	return data.val, true
}

func (c *cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()

		for key, entry := range c.store {
			if time.Since(entry.createdAt) > c.interval {
				delete(c.store, key)
			}
		}

		c.mu.Unlock()
	}
}
