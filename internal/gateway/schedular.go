// Worker acquisition and scheduling errorspackage gateway
package gateway

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/worker"
)

func (g *Gateway) acquireWorker(
	w http.ResponseWriter, r *http.Request, model string, prefixKey *[32]byte,
) (*worker.Worker, bool) {

	waitCtx, cancel := context.WithTimeout(
		r.Context(), 10*time.Second,
	)
	defer cancel()

	selectedWorker, err := g.registry.Acquire(waitCtx, model, prefixKey)

	if err == nil {
		return selectedWorker, true
	}

	if r.Context().Err() != nil {
		return nil, false
	}

	switch err {
	case worker.ErrNotFound:
		http.Error(w, "Model not found",
			http.StatusNotFound)

	case worker.ErrNotHealthy:
		http.Error(w, "No healthy workers available",
			http.StatusServiceUnavailable)

	case context.DeadlineExceeded:
		http.Error(w, "Worker waiting timeout",
			http.StatusServiceUnavailable)

	case worker.ErrQueueFull:
		http.Error(w, "Waiting queue is full",
			http.StatusServiceUnavailable)

	default:
		log.Printf("Worker acquisition error: %v", err)
		http.Error(w, "Internal server error",
			http.StatusInternalServerError)
	}

	return nil, false
}
