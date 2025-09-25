package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	mu       sync.Mutex
	store    map[string]cacheEntry
	interval time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		store:    make(map[string]cacheEntry),
		interval: interval,
	}

	go cache.reapLoop()
	return cache
}

func (c *Cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.store[key] = cacheEntry{
		val:       value,
		createdAt: time.Now(),
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	res, ok := c.store[key]
	if !ok {
		return nil, false
	}
	return res.val, true
}

func (c *Cache) reapLoop() {
	timer := time.NewTicker(c.interval)
	defer timer.Stop()

	for range timer.C {
		for i, v := range c.store {
			if time.Since(v.createdAt) > c.interval {
				c.mu.Lock()
				delete(c.store, i)
				c.mu.Unlock()
			}
		}
	}
}
