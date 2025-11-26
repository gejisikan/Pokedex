package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	maps map[string]cacheEntry
	mu   sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	cache := Cache{maps: map[string]cacheEntry{}}
	go cache.reapLoop(interval)
	return &cache
}

func (c *Cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.maps[key] = cacheEntry{createdAt: time.Now(), val: value}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	value, ok := c.maps[key]
	if ok {
		return value.val, true
	} else {
		return nil, false
	}
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		currentTime := <-ticker.C
		c.mu.Lock()
		for key, value := range c.maps {
			if currentTime.Sub(value.createdAt) > interval {
				delete(c.maps, key)
			}
		}
		c.mu.Unlock()
	}

}
