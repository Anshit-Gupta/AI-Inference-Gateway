package cache

import (
	"bytes"
	"fmt"
	"sync"
	"time"
)

type Cache struct {
	cacheMap         map[[32]byte]Entry
	mu               sync.Mutex
	ttl              time.Duration
	maxEntries       int
	maxResponseBytes int
}

type Entry struct {
	response  []byte
	expiresAt time.Time
}

func NewCache(ttl time.Duration, maxEntries int, maxResponseBytes int) (*Cache, error) {
	if ttl <= 0 || maxEntries <= 0 || maxResponseBytes <= 0 {
		return nil, fmt.Errorf("cache configuration must be positive")
	}

	return &Cache{
		cacheMap:         make(map[[32]byte]Entry),
		ttl:              ttl,
		maxEntries:       maxEntries,
		maxResponseBytes: maxResponseBytes,
	}, nil
}

func (c *Cache) Get(key [32]byte) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, exists := c.cacheMap[key]

	if !exists {
		return nil, false
	}

	if !time.Now().Before(entry.expiresAt) {
		delete(c.cacheMap, key)
		return nil, false
	}

	return bytes.Clone(entry.response), true
}

func (c *Cache) Set(key [32]byte, response []byte) {
	if len(response) > c.maxResponseBytes {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	_, exists := c.cacheMap[key]

	if !exists && len(c.cacheMap) >= c.maxEntries {
		now := time.Now()

		// Prefer evicting an expired entry.
		for k, v := range c.cacheMap {
			if !now.Before(v.expiresAt) {
				delete(c.cacheMap, k)
				break
			}
		}

		// If no expired entry was found, evict any entry.
		if len(c.cacheMap) >= c.maxEntries {
			for k := range c.cacheMap {
				delete(c.cacheMap, k)
				break
			}
		}
	}

	c.cacheMap[key] = Entry{
		response:  bytes.Clone(response),
		expiresAt: time.Now().Add(c.ttl),
	}
}
