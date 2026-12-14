// Token estimation, reservation and reconciliation
package gateway

import (
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/ratelimit"
	"net/http"
)

func (g *Gateway) reserveTokens(w http.ResponseWriter, req Request) (int, bool) {
	contents := make([]string, 0, len(req.Messages))

	for _, message := range req.Messages {
		contents = append(contents, message.Content)
	}

	reservedTokens, err := ratelimit.EstimateTokens( //get the estimate token
		contents, *req.MaxTokens,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return 0, false
	}

	if !g.limiter.Allow(reservedTokens) { //actually checking
		http.Error(w, "Token budget exceeded", http.StatusTooManyRequests)
		return 0, false
	}

	return reservedTokens, true

}
