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

// verifies that the entire reservation becomes available again after a refund
func TestRefund(t *testing.T) {
	b, _ := NewTokenBucket(1000, 0.001)

	if !b.Allow(800) {
		t.Fatal("initial reservation failed")
	}

	b.Refund(800)

	if !b.Allow(1000) {
		t.Fatal("full refund failed")
	}
}

// Reconciliation - unused token
func TestReconcileRefund(t *testing.T) {
	b, _ := NewTokenBucket(1000, 0.001)

	if !b.Allow(800) {
		t.Fatal("initial reservation failed")
	}

	b.Reconcile(800, 300)

	if !b.Allow(700) {
		t.Fatal("unused tokens were not refunded")
	}

	if b.Allow(1) {
		t.Fatal("bucket allowed excess consumption")
	}
}

// Reconciliation - additional changes
func TestReconcileAdditionalCharge(t *testing.T) {
	b, _ := NewTokenBucket(1000, 0.001)

	if !b.Allow(600) {
		t.Fatal("initial reservation failed")
	}

	b.Reconcile(600, 900)

	if b.Allow(101) {
		t.Fatal("additional charge was not deducted")
	}

	if !b.Allow(100) {
		t.Fatal("remaining balance should be sufficient")
	}
}

// token debt
func TestTokenDebt(t *testing.T) {
	b, _ := NewTokenBucket(1000, 0.001)

	if !b.Allow(900) {
		t.Fatal("initial reservation failed")
	}

	b.Reconcile(900, 1200)

	if b.available >= 0 {
		t.Fatal("expected negative token balance")
	}

	if b.Allow(1) {
		t.Fatal("request admitted despite token debt")
	}

	b.Refund(300)

	if !b.Allow(100) {
		t.Fatal("bucket did not recover from debt")
	}
}
