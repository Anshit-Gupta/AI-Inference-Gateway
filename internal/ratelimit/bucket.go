package ratelimit

import (
	"fmt"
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
