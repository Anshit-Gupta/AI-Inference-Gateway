package ratelimit

import (
	"sync"
	"testing"
	"time"
)

func TestTokenDeduction(t *testing.T) {
	b, err := NewTokenBucket(1000, 100)
	if err != nil {
		t.Fatal(err)
	}

	if !b.Allow(600) {
		t.Fatal("expected 600 tokens to be allowed")
	}

	if !b.Allow(400) {
		t.Fatal("expected 400 tokens to be allowed")
	}

	if b.Allow(100) {
		t.Fatal("expected request to be rejected")
	}
}

func TestTokenRefill(t *testing.T) {
	b, err := NewTokenBucket(1000, 100)
	if err != nil {
		t.Fatal(err)
	}

	b.Allow(1000)

	time.Sleep(2 * time.Second)

	if !b.Allow(150) {
		t.Fatal("expected tokens to be replenished")
	}
}

func TestInvalidCost(t *testing.T) {
	b, err := NewTokenBucket(1000, 100)
	if err != nil {
		t.Fatal(err)
	}

	if b.Allow(-100) {
		t.Fatal("negative cost should be rejected")
	}

	if b.Allow(0) {
		t.Fatal("zero cost should be rejected")
	}

	if b.Allow(1100) {
		t.Fatal("cost exceeding capacity should be rejected")
	}
}

func TestConcurrentRequests(t *testing.T) {
	b, err := NewTokenBucket(1000, 0.001)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	results := make(chan bool, 20)

	for i := 0; i < 20; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			results <- b.Allow(100)
		}()
	}

	wg.Wait()
	close(results)

	accepted := 0

	for result := range results {
		if result {
			accepted++
		}
	}

	if accepted != 10 {
		t.Fatalf("expected 10 accepted requests, got %d", accepted)
	}
}
