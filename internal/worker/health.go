package worker

import (
	"log"
	"net/http"
	"time"
)

func (r *Registry) HealthCheck() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	r.checkWorkers()
	for range ticker.C {
		r.checkWorkers()
	}
}

func (r *Registry) checkWorkers() {
	client := &http.Client{
		Timeout: 2 * time.Second,
	}

	for _, W := range r.workers {
		resp, err := client.Get(W.URL + "/api/tags")

		healthy := err == nil && resp.StatusCode == http.StatusOK

		log.Printf("[HEALTH] Backend: %s | Healthy: %t | Error: %v",
			W.URL, healthy, err)

		r.mu.Lock()
		W.Healthy = healthy
		r.mu.Unlock()

		if err == nil {
			resp.Body.Close()
		}

	}

}
