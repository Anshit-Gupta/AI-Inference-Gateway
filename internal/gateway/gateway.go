package gateway

import (
	"log"
	"net/http"

	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/cache"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/ratelimit"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/worker"
)

type Gateway struct {
	registry *worker.Registry
	limiter  *ratelimit.TokenBucket
	cache    *cache.Cache
}

func NewGateway(
	registry *worker.Registry,
	limiter *ratelimit.TokenBucket,
	cache *cache.Cache,
) *Gateway {
	return &Gateway{
		registry: registry,
		limiter:  limiter,
		cache:    cache,
	}
}

func (g *Gateway) HandleRequest(w http.ResponseWriter, r *http.Request) {

	// Parse and validate request
	req, body, err := parseRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Reserve token budget
	reservedTokens, ok := g.reserveTokens(w, req)
	if !ok {
		return
	}

	// Acquire worker
	selectedWorker, ok := g.acquireWorker(w, r, req.Model)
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
	actualTokens, hasUsage := writeResponse(w, resp)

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
} //write response ??
