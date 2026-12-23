package cache

import (
	"crypto/sha256"
	"sync"
	"testing"
	"time"
)

func TestCacheHit(t *testing.T) {
	c, _ := NewCache(time.Minute, 10, 1024)

	key := sha256.Sum256([]byte("request A"))

	c.Set(key, []byte("response A"))

	response, found := c.Get(key)

	if !found || string(response) != "response A" {
		t.Fatal("expected cached response")
	}
}

func TestCacheMiss(t *testing.T) {
	c, _ := NewCache(time.Minute, 10, 1024)

	key := sha256.Sum256([]byte("unknown request"))

	response, found := c.Get(key)

	if found || response != nil {
		t.Fatal("expected cache miss")
	}
}

func TestExpiration(t *testing.T) {
	c, _ := NewCache(time.Minute, 10, 1024)

	key := sha256.Sum256([]byte("request A"))
	c.Set(key, []byte("response A"))

	// Simulate an expired entry.
	entry := c.cacheMap[key]
	entry.expiresAt = time.Now().Add(-time.Second)
	c.cacheMap[key] = entry

	response, found := c.Get(key)

	if found || response != nil {
		t.Fatal("expired entry should return a cache miss")
	}

	if len(c.cacheMap) != 0 {
		t.Fatal("expired entry should be deleted")
	}
}

func TestOverwrite(t *testing.T) {
	c, _ := NewCache(time.Minute, 2, 1024)

	keyA := sha256.Sum256([]byte("A"))
	keyB := sha256.Sum256([]byte("B"))

	c.Set(keyA, []byte("old response"))
	c.Set(keyB, []byte("response B"))

	oldExpiry := c.cacheMap[keyA].expiresAt

	c.Set(keyA, []byte("new response"))

	response, found := c.Get(keyA)

	if !found || string(response) != "new response" {
		t.Fatal("expected updated response")
	}

	if _, found := c.Get(keyB); !found {
		t.Fatal("overwriting should not evict another entry")
	}

	if len(c.cacheMap) != 2 {
		t.Fatal("overwriting should not change cache size")
	}

	if c.cacheMap[keyA].expiresAt.Before(oldExpiry) {
		t.Fatal("expiration should not move backwards")
	}
}

func TestCapacity(t *testing.T) {
	c, _ := NewCache(time.Minute, 2, 1024)

	keyA := sha256.Sum256([]byte("A"))
	keyB := sha256.Sum256([]byte("B"))
	keyC := sha256.Sum256([]byte("C"))

	c.Set(keyA, []byte("response A"))
	c.Set(keyB, []byte("response B"))
	c.Set(keyC, []byte("response C"))

	if len(c.cacheMap) != 2 {
		t.Fatal("cache exceeded maximum capacity")
	}

	if _, found := c.Get(keyC); !found {
		t.Fatal("new entry should be cached")
	}

	_, foundA := c.Get(keyA)
	_, foundB := c.Get(keyB)

	if foundA == foundB {
		t.Fatal("exactly one old entry should be evicted")
	}
}

func TestExpiredFirstEviction(t *testing.T) {
	c, _ := NewCache(time.Minute, 2, 1024)

	keyA := sha256.Sum256([]byte("A"))
	keyB := sha256.Sum256([]byte("B"))
	keyC := sha256.Sum256([]byte("C"))

	c.Set(keyA, []byte("response A"))
	c.Set(keyB, []byte("response B"))

	// Mark A as expired.
	entry := c.cacheMap[keyA]
	entry.expiresAt = time.Now().Add(-time.Second)
	c.cacheMap[keyA] = entry

	c.Set(keyC, []byte("response C"))

	if _, exists := c.cacheMap[keyA]; exists {
		t.Fatal("expired entry should be evicted first")
	}

	if _, found := c.Get(keyB); !found {
		t.Fatal("valid entry should be retained")
	}

	if _, found := c.Get(keyC); !found {
		t.Fatal("new entry should be cached")
	}
}

func TestResponseSizeLimit(t *testing.T) {
	c, _ := NewCache(time.Minute, 2, 5)

	key := sha256.Sum256([]byte("A"))

	c.Set(key, []byte("Hello World"))

	if _, found := c.Get(key); found {
		t.Fatal("oversized response should not be cached")
	}

	// Exactly five bytes should be accepted.
	c.Set(key, []byte("Hello"))

	if _, found := c.Get(key); !found {
		t.Fatal("response within limit should be cached")
	}

	// An oversized replacement should not remove the old entry.
	c.Set(key, []byte("Hello World"))

	response, found := c.Get(key)

	if !found || string(response) != "Hello" {
		t.Fatal("oversized replacement should be ignored")
	}
}

func TestSliceOwnership(t *testing.T) {
	c, _ := NewCache(time.Minute, 10, 1024)

	key := sha256.Sum256([]byte("A"))
	original := []byte("Hello")

	c.Set(key, original)

	// Modify the original input.
	original[0] = 'J'

	response, found := c.Get(key)

	if !found || string(response) != "Hello" {
		t.Fatal("original slice modified cached data")
	}

	// Modify the retrieved response.
	response[0] = 'Y'

	response, found = c.Get(key)

	if !found || string(response) != "Hello" {
		t.Fatal("retrieved slice modified cached data")
	}
}

func TestConcurrentAccess(t *testing.T) {
	c, _ := NewCache(time.Minute, 10, 1024)

	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			key := sha256.Sum256([]byte{byte(i)})

			c.Set(key, []byte("response"))
			c.Get(key)
		}(i)
	}

	wg.Wait()

	if len(c.cacheMap) != 10 {
		t.Fatal("unexpected cache size after concurrent access")
	}
}

func TestInvalidConfiguration(t *testing.T) {
	if _, err := NewCache(0, 10, 1024); err == nil {
		t.Fatal("expected error for invalid TTL")
	}

	if _, err := NewCache(time.Minute, 0, 1024); err == nil {
		t.Fatal("expected error for invalid capacity")
	}

	if _, err := NewCache(time.Minute, 10, 0); err == nil {
		t.Fatal("expected error for invalid response size")
	}
}
