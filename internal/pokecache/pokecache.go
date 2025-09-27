package pokecache

import (
	"sync"
	"time"
)

func NewCache(interval time.Duration) *Cache {
	//Need to return pointer to struct, as we don't want a copy of it
	cache := &Cache{
		cacheEntries: make(map[string]CacheEntry),
	}
	go cache.reapLoop(interval)
	return cache
}

type Cache struct {
	cacheEntries map[string]CacheEntry
	mu           sync.Mutex
}

type CacheEntry struct {
	createdAt time.Time
	val       []byte
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.cacheEntries[key]
	if !ok {
		entry = CacheEntry{createdAt: time.Now()}
	}
	entry.val = val

	c.cacheEntries[key] = entry
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.cacheEntries[key]
	if !ok {
		return nil, false
	}

	return entry.val, true
}

func (c *Cache) reapLoop(interval time.Duration) {
	//Create timer
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// When a tick is delivered, execute a loop
	for range ticker.C {
		now := time.Now()

		c.mu.Lock()
		// Delete entries that exceed interval
		for key, value := range c.cacheEntries {
			if now.Sub(value.createdAt) > interval {
				delete(c.cacheEntries, key)
			}
		}
		c.mu.Unlock()
	}
}
