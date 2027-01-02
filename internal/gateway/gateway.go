package gateway

import (
	"crypto/sha256"
	"log"
	"mime"
	"net/http"
	"time"

	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/cache"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/metrics"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/ratelimit"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/worker"
)

type Gateway struct {
	registry *worker.Registry
	limiter  *ratelimit.TokenBucket
	cache    *cache.Cache
	metrics  *metrics.Metrics
}

func NewGateway(
	registry *worker.Registry,
	limiter *ratelimit.TokenBucket,
	cache *cache.Cache,
	metrics *metrics.Metrics,
) *Gateway {
	return &Gateway{
		registry: registry,
		limiter:  limiter,
		cache:    cache,
		metrics:  metrics,
	}
}

func (g *Gateway) HandleRequest(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	//count req
	g.metrics.TotalRequests.Add(1)

	//using defer to avoid writing failed req add in every error
	successful := false

	defer func() {
		elapsed := time.Since(start)
		g.metrics.TotalLatencyNs.Add(uint64(elapsed.Nanoseconds()))

		if successful {
			g.metrics.SuccessfulRequests.Add(1)
		} else {
			g.metrics.FailedRequests.Add(1)
		}
	}()

	// Parse and validate request
	req, body, err := parseRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	prefixKey, hasPrefix := generatePrefixKey(req)
	//since we are passing *prefix , in case it does not exist we have to create it
	var prefix *[32]byte

	if hasPrefix {
		prefix = &prefixKey
	}

	//cache
	eligible := g.cacheEligible(r, req)
	if eligible {
		//cache hit
		if cacheHit := g.serveCachedResponse(w, body); cacheHit == true {
			g.metrics.CacheHits.Add(1)
			successful = true
			return
		}
		g.metrics.CacheMisses.Add(1)
	}

	// Reserve token budget
	reservedTokens, ok := g.reserveTokens(w, req)
	if !ok {
		return
	}

	// Acquire worker

	acquireStart := time.Now()
	selectedWorker, ok := g.acquireWorker(w, r, req.Model, prefix)
	//update metrics
	g.metrics.TotalAcquireTimeNs.Add(
		uint64(time.Since(acquireStart).Nanoseconds()),
	)
	g.metrics.AcquireAttempts.Add(1)

	if !ok {
		//since the worker acquring failed we refund the tokens
		g.limiter.Refund(reservedTokens)
		return
	}

	defer g.registry.Release(selectedWorker.ID)

	// Forward request
	resp, err := forwardRequest(r, body, selectedWorker.URL)
	if err != nil {
		log.Printf("Forwarding error: %v", err)
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Return response and obtain actual usage
	responseBody, actualTokens, hasUsage := g.writeResponse(w, resp, start)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		successful = true
	}

	//cache the response if eligible

	if eligible {
		//we cachee only succesful http reponses
		contentType := resp.Header.Get("Content-Type")
		mediaType, _, _ := mime.ParseMediaType(contentType)
		if resp.StatusCode == 200 && mediaType == "application/json" {
			key := sha256.Sum256(body)
			g.cache.Set(key, responseBody)
		}

	}

	// Reconcile token budget
	if hasUsage {
		g.limiter.Reconcile(reservedTokens, actualTokens)

		log.Printf(
			"[TOKENS] Reserved: %d | Actual: %d | Adjustment: %d",
			reservedTokens,
			actualTokens,
			reservedTokens-actualTokens,
		)
	}

	//Recording prefix affinity
	if hasPrefix && resp.StatusCode == http.StatusOK {
		g.registry.SetAffinity(prefixKey, selectedWorker.ID)
	}
} //write response ??
