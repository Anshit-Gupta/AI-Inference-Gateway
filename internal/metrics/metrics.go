package metrics

import (
	"sync/atomic"
)

type Metrics struct {
	TotalRequests      atomic.Uint64
	SuccessfulRequests atomic.Uint64
	FailedRequests     atomic.Uint64
	CacheHits          atomic.Uint64
	CacheMisses        atomic.Uint64
	PrefixAffinityHits atomic.Uint64
}

func NewMetrics() *Metrics {
	return &Metrics{}
}
