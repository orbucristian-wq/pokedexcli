
package pokecache

import (
    "sync"
    "time"
)

type Cache struct {
    entries map[string]cacheEntry
    mu      sync.Mutex
}

type cacheEntry struct {
    createdAt time.Time
    val       []byte
}

func NewCache(interval time.Duration) *Cache {




	c :=  &Cache{
		 entries: make(map[string]cacheEntry),
    }

	go c.reapLoop(interval)

	return c

}






func (c *Cache) Add(key string, val []byte) {
    c.mu.Lock()
    defer c.mu.Unlock()

    x := cacheEntry{
        createdAt: time.Now(),
        val:       val,
    }

    c.entries[key] = x
}

func (c *Cache) Get(key string) ([]byte, bool) {
    c.mu.Lock()
    defer c.mu.Unlock()

    comma, ok := c.entries[key]
    if !ok {
        return nil, false
    }

    return comma.val, true
}

func (c *Cache) reapLoop(interval time.Duration) {
    ticker := time.NewTicker(interval)
    defer ticker.Stop()

    for {
        <-ticker.C

        c.mu.Lock()
		for key , value := range c.entries {
			x := time.Since(value.createdAt)
			if x >interval {
				delete(c.entries, key)

			}

		}



        c.mu.Unlock()
    }
}

