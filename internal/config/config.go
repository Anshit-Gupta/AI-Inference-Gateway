package config

import (
	"encoding/json"

	"os"
)

type WorkerConfig struct {
	ID       string   `json:"id"`
	URL      string   `json:"url"`
	Models   []string `json:"models"`
	Capacity int      `json:"capacity"`
}

type RateLimitConfig struct {
	Capacity   int     `json:"capacity"`
	RefillRate float64 `json:"refill_rate"`
}
type CacheConfig struct {
	Enabled          bool `json:"enabled"`
	TTLSeconds       int  `json:"ttl_seconds"`
	MaxEntries       int  `json:"max_entries"`
	MaxResponseBytes int  `json:"max_response_bytes"`
}

type Config struct {
	Port      int             `json:"port"`
	Workers   []WorkerConfig  `json:"workers"`
	RateLimit RateLimitConfig `json:"rate_limit"`
	Cache     CacheConfig     `json:"cache`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	var cfg Config
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil

}
