package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/config"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/gateway"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/ratelimit"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/worker"
)

func main() {

	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatalf("Error reading config file %q", err)
	}

	registry := worker.NewRegistry()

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

	limiter, err := ratelimit.NewTokenBucket(cfg.RateLimit.Capacity, cfg.RateLimit.RefillRate)
	if err != nil {
		log.Fatalf("error creating a bucket : %v", err)
	}
	gw := gateway.NewGateway(registry, limiter)

	go registry.HealthCheck()
	http.HandleFunc("/v1/chat/completions", gw.HandleRequest)
	port := fmt.Sprintf(":%d", cfg.Port)
	err = http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalf("error starting the server %v", err)
	}
}
