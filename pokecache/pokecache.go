package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	data map[string]cacheEntry
	mu   *sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) Cache {
	var mu sync.Mutex
	cache := Cache{make(map[string]cacheEntry), &mu}
	go cache.reapLoop(interval)
	return cache
}

func (c Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for t := range ticker.C {
		c.mu.Lock()

		for key, entry := range c.data {
			if t.Sub(entry.createdAt).Abs() >= interval {
				delete(c.data, key)
			}
		}

		c.mu.Unlock()
	}
}

func (c Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry := cacheEntry{}
	entry.createdAt = time.Now()
	entry.val = val
	c.data[key] = entry
}

func (c Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.data[key]
	if !ok {
		return nil, ok
	}
	return entry.val, ok
}
