<div align="center">

# AI Inference Gateway

**One endpoint. Multiple inference workers. Intelligent scheduling.**

A lightweight LLM inference gateway built in Go for model-aware routing, capacity-aware scheduling, token-based admission control and cache-aware request placement.

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Ollama](https://img.shields.io/badge/Ollama-111111?style=for-the-badge&logo=ollama&logoColor=white)
![API](https://img.shields.io/badge/API-OpenAI_Compatible-10A37F?style=for-the-badge)

[Architecture](#architecture) · [Features](#features) · [Quickstart](#quickstart) · [Benchmarks](#benchmarks) · [Observability](#observability)

</div>

---

## Overview

AI Inference Gateway provides a unified entry point for multiple LLM inference workers, handling request scheduling, resource allocation, overload protection and response reuse independently of model execution.

Built using Go's standard library, with Ollama as the initial inference backend. Workers communicate over HTTP and can be deployed independently across machines.

## Architecture

<div align="center">
  <img src="./architecture.png" alt="AI Inference Gateway Architecture" width="100%" />
</div>

## Features

| Component | Capabilities |
| :--- | :--- |
| **Request Routing** | Model-aware and health-aware routing, least-active-request load balancing |
| **Scheduling** | Atomic worker acquisition, configurable concurrency limits, automatic worker recovery detection |
| **Backpressure** | Bounded, event-driven request waiting with timeouts and cancellation |
| **Token Admission** | Token bucket rate limiting, lazy replenishment, estimated token reservation |
| **Token Accounting** | Reservation refunds, non-streaming usage reconciliation and token debt accounting |
| **Response Caching** | SHA-256 request hashing, configurable TTL, bounded storage and expired-first eviction |
| **Prefix-Aware Routing** | System-prefix affinity, dynamic worker preference and capacity-aware fallback |
| **Streaming** | Incremental SSE forwarding, explicit flushing and client cancellation propagation |
| **Observability** | Atomic request counters, cache hit ratios, request and worker acquisition latency |

### Cache-Aware Scheduling

The gateway implements two complementary optimization strategies:

- **Exact response caching:** Reuses previously generated responses, bypassing token reservation, scheduling and inference entirely.
- **Prefix-aware routing:** Prefers workers that previously processed the same model and system-message prefix, increasing the opportunity for backend KV-cache reuse.

Worker health and capacity constraints always take precedence over prefix affinity.

Actual KV-cache allocation, retention and reuse remain the responsibility of the inference backend.

## Quickstart

**Prerequisites:** Go and [Ollama](https://ollama.com/).

```bash
git clone https://github.com/Anshit-Gupta/AI-Inference-Gateway.git
cd AI-Inference-Gateway

ollama pull llama3.2:3b
```

Ensure Ollama is running and configure `config.json` with the worker URL, supported models, concurrency limits, token budget and cache settings.

Start the gateway:

```bash
go run ./cmd/gateway
```

Create `request.json`:

```json
{
  "model": "llama3.2:3b",
  "messages": [
    {
      "role": "system",
      "content": "You are an expert backend engineer."
    },
    {
      "role": "user",
      "content": "Explain how databases work."
    }
  ],
  "max_tokens": 256,
  "stream": false
}
```

Send an inference request:

```bash
curl -i -H "Content-Type: application/json" -d "@request.json" http://localhost:8080/v1/chat/completions
```

Enable exact response caching by adding:

```bash
-H "X-Cache-Enabled: true"
```

Eligible requests return `X-Cache: MISS` or `X-Cache: HIT`.

For streaming, set `"stream": true` and use `curl -N`.

On Windows PowerShell, use `curl.exe`.

## API

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `POST` | `/v1/chat/completions` | OpenAI-compatible chat completion forwarding |
| `GET` | `/metrics` | Gateway runtime metrics |

### Local Multi-Worker Deployment

Mock inference workers are included for testing scheduling, concurrency and overload protection without requiring multiple GPUs.

```bash
go run ./cmd/mockworker -port=:8081 -id=worker-1
go run ./cmd/mockworker -port=:8082 -id=worker-2
go run ./cmd/mockworker -port=:8083 -id=worker-3
```

Run each worker in a separate terminal and register their URLs in `config.json`.

## Benchmarks

### Concurrent Scheduling & Backpressure

**Test configuration:** Three mock workers, concurrency limit of one request per worker, three-second simulated inference latency, ten waiting slots and a ten-second acquisition timeout.

| Concurrent Requests | Completed | Rejected | Total Time |
| ---: | ---: | ---: | ---: |
| 6 | 6 | 0 | 6.03s |
| 15 | 12 | 3 | 12.04s |
| 20 | 12 | 8 | 12.02s |

These results demonstrate bounded scheduling and overload protection under simulated inference workloads, prior to the introduction of token-based admission control.

### Functional Validation

| Behaviour | Result |
| :--- | :--- |
| Concurrent worker allocation | Passed |
| Worker capacity enforcement | Passed |
| Queue saturation and timeout handling | Passed |
| Token budget enforcement | Passed |
| Token refunds and usage reconciliation | Passed |
| Exact response cache HIT/MISS | Passed |
| Prefix affinity selection | Passed |
| Unhealthy preferred worker fallback | Passed |
| Dynamic prefix affinity reassignment | Passed |

Validated using mock workers and local Ollama inference with `llama3.2:3b`.

GPU inference throughput and KV-cache performance improvements have not yet been benchmarked.

## Observability

The gateway exposes an in-memory JSON metrics endpoint.

```bash
curl http://localhost:8080/metrics
```

Available metrics include:

- Total, successful and failed requests.
- Cache hits, misses and hit ratio.
- Average end-to-end request latency.
- Worker acquisition attempts and average acquisition latency.

Metrics are maintained using atomic counters to support concurrent request handling.

## Project Structure

```text
.
├── cmd/
│   ├── gateway/       # Gateway entry point
│   └── mockworker/    # Simulated inference backend
├── internal/
│   ├── cache/         # Response caching and eviction
│   ├── config/        # Configuration management
│   ├── gateway/       # Request handling and streaming
│   ├── metrics/       # Runtime instrumentation
│   ├── ratelimit/     # Token admission and accounting
│   └── worker/        # Registry, scheduling and prefix affinity
├── config.json
└── go.mod
```

## Testing

```bash
go test ./...
go test -race ./...
```

## Design Trade-offs

- Centralized, in-memory scheduling and resource management.
- Heuristic token estimation instead of model-specific tokenization.
- Global token budget and non-FIFO request waiting.
- Exact response caching without tenant isolation.
- Prefix affinity estimates cache locality rather than inspecting backend KV-cache state.
- Actual token usage reconciliation is currently limited to non-streaming responses.
- Request success metrics are based on HTTP status rather than complete stream delivery.

## Upcoming

- Inference-specific metrics: TTFT and token throughput.
- Controlled latency and throughput benchmarks.
- Docker Compose deployment.
- Prometheus and Grafana integration.

---

<div align="center">

**Inference Routing · Resource Scheduling · LLM Serving Infrastructure**

`Go` · `Backend Engineering` · `AI Infrastructure`

</div>