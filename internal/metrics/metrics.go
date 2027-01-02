package metrics

import (
	"sync/atomic"
)

// stores and updates live counters using atomic operations.
type Metrics struct {
	TotalRequests      atomic.Uint64
	SuccessfulRequests atomic.Uint64
	FailedRequests     atomic.Uint64
	CacheHits          atomic.Uint64
	CacheMisses        atomic.Uint64
	PrefixAffinityHits atomic.Uint64
	TotalLatencyNs     atomic.Uint64
	TotalAcquireTimeNs atomic.Uint64
	AcquireAttempts    atomic.Uint64
	TotalTTFTNs        atomic.Uint64
	TTFTSamples        atomic.Uint64
}

// represents readable metric values that we can return as JSON.
type Snapshot struct {
	TotalRequests      uint64 `json:"total_requests"`
	SuccessfulRequests uint64 `json:"successful_requests"`
	FailedRequests     uint64 `json:"failed_requests"`
	CacheHits          uint64 `json:"cache_hits"`
	CacheMisses        uint64 `json:"cache_misses"`
	PrefixAffinityHits uint64 `json:"prefix_affinity_hits"`
	AcquireAttempts    uint64 `json:"acquire_attempts"`

	TTFTSamples          uint64  `json:"ttft_samples"`
	AverageTTFTMs        float64 `json:"average_ttft_ms"`
	CacheHitRatio        float64 `json:"cache_hit_ratio"`
	AverageLatencyMs     float64 `json:"average_latency_ms"`
	AverageAcquisitionMs float64 `json:"average_acquisition_ms"`
}

func NewMetrics() *Metrics {
	return &Metrics{}
}

func (m *Metrics) Snapshot() Snapshot {
	s := Snapshot{
		TotalRequests:      m.TotalRequests.Load(),
		SuccessfulRequests: m.SuccessfulRequests.Load(),
		FailedRequests:     m.FailedRequests.Load(),
		CacheHits:          m.CacheHits.Load(),
		CacheMisses:        m.CacheMisses.Load(),
		PrefixAffinityHits: m.PrefixAffinityHits.Load(),
		AcquireAttempts:    m.AcquireAttempts.Load(),
		TTFTSamples:        m.TTFTSamples.Load(),
	}

	// Cache hit ratio
	totalLookups := s.CacheHits + s.CacheMisses

	if totalLookups > 0 {
		s.CacheHitRatio = float64(s.CacheHits) / float64(totalLookups)
	}

	// Average request latency
	completedRequests := s.SuccessfulRequests + s.FailedRequests

	if completedRequests > 0 {
		s.AverageLatencyMs = float64(m.TotalLatencyNs.Load()) /
			float64(completedRequests) / 1e6
	}

	// Average worker acquisition latency
	if s.AcquireAttempts > 0 {
		s.AverageAcquisitionMs = float64(m.TotalAcquireTimeNs.Load()) /
			float64(s.AcquireAttempts) / 1e6
	}

	//time to first token

	if s.TTFTSamples > 0 {
		s.AverageTTFTMs = float64(m.TotalTTFTNs.Load()) / float64(m.TTFTSamples.Load()) / 1e6
	}

	return s
}
