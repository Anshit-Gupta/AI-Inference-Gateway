package ratelimit

import (
	"fmt"
	"log"
	"sync"
	"time"
)

type TokenBucket struct {
	capacity    int
	available   float64
	lastUpdated time.Time
	refillrate  float64
	mu          sync.Mutex
}

func NewTokenBucket(capacity int, refillrate float64) (*TokenBucket, error) {
	if capacity <= 0 || refillrate <= 0 {
		return nil, fmt.Errorf("Invalid capacity or refillrate")
	}
	return &TokenBucket{
		capacity:    capacity,
		available:   float64(capacity),
		refillrate:  refillrate,
		lastUpdated: time.Now(),
	}, nil
}

func (b *TokenBucket) Allow(cost int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	//cal elapsed time
	now := time.Now()
	elapsed := now.Sub(b.lastUpdated).Seconds()

	replenishedtToken := elapsed * b.refillrate

	b.available = min(
		b.available+replenishedtToken,
		float64(b.capacity),
	)

	b.lastUpdated = now

	//check if cost is valid
	if cost <= 0 {
		return false
	}

	if float64(cost) > b.available {
		return false
	}

	b.available -= float64(cost)
	return true

}

func (b *TokenBucket) Refund(tokens int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if tokens <= 0 {
		return
	}

	now := time.Now()
	elapsed := now.Sub(b.lastUpdated).Seconds()

	replenishedtToken := elapsed * b.refillrate

	b.available = min(
		b.available+replenishedtToken+float64(tokens),
		float64(b.capacity),
	)

	b.lastUpdated = now

	log.Printf(
		"[REFUND] Refunded: %d | Available: %.2f",
		tokens,
		b.available,
	)

}

func (b *TokenBucket) Reconcile(reserved, actual int) {
	if reserved <= 0 || actual < 0 {
		return
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(b.lastUpdated).Seconds()

	replenishedTokens := elapsed * b.refillrate

	b.available = min(
		b.available+replenishedTokens,
		float64(b.capacity),
	)

	difference := reserved - actual

	b.available = min(
		b.available+float64(difference),
		float64(b.capacity),
	)

	b.lastUpdated = now
}
