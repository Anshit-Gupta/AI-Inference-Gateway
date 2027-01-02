package main

import (
	"encoding/json"
	"fmt"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/cache"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/config"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/gateway"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/metrics"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/ratelimit"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/worker"
	"log"
	"net/http"
	"time"
)

func main() {

	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatalf("Error reading config file %q", err)
	}

	m := metrics.NewMetrics()
	registry := worker.NewRegistry(m)

	for _, w := range cfg.Workers {
		var newWorker worker.Worker
		newWorker.ID = w.ID
		newWorker.URL = w.URL
		newWorker.Models = w.Models
		newWorker.Healthy = true
		newWorker.Capacity = w.Capacity

		err := registry.Register(&newWorker)
		if err != nil {
			log.Fatalf("Error registering worker %q", err)
		}
	}

	fmt.Print(registry.List())

	limiter, err := ratelimit.NewTokenBucket(
		cfg.RateLimit.Capacity,
		cfg.RateLimit.RefillRate,
	)
	if err != nil {
		log.Fatalf("error creating a bucket : %v", err)
	}

	// Initialize response cache if enabled.
	var responseCache *cache.Cache

	if cfg.Cache.Enabled {
		responseCache, err = cache.NewCache(
			time.Duration(cfg.Cache.TTLSeconds)*time.Second,
			cfg.Cache.MaxEntries,
			cfg.Cache.MaxResponseBytes,
		)
		if err != nil {
			log.Fatalf("error creating cache: %v", err)
		}
	}

	gw := gateway.NewGateway(registry, limiter, responseCache, m)

	go registry.HealthCheck()
	http.HandleFunc("/v1/chat/completions", gw.HandleRequest)

	//metrics
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		response := map[string]any{
			"gateway": m.Snapshot(),
			"workers": registry.Snapshot(),
		}

		json.NewEncoder(w).Encode(response)
	})
	port := fmt.Sprintf(":%d", cfg.Port)
	err = http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalf("error starting the server %v", err)
	}
}
