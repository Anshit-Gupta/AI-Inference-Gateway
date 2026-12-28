
<div align="center">

# AI Inference Gateway

**One endpoint. Multiple inference workers. Intelligent request scheduling.**

A lightweight LLM inference gateway written in Go, featuring model-aware routing, capacity-aware scheduling, token-based admission control, SSE streaming and response caching.

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Ollama](https://img.shields.io/badge/Ollama-111111?style=for-the-badge&logo=ollama&logoColor=white)
![API](https://img.shields.io/badge/API-OpenAI_Compatible-10A37F?style=for-the-badge)

[Architecture](#architecture) · [Features](#features) · [Quickstart](#quickstart) · [Benchmarks](#benchmarks) · [Roadmap](#roadmap)

</div>

---

## Overview

LLM inference workloads have variable token costs, limited compute capacity and long-lived streaming connections.

AI Inference Gateway sits between clients and inference workers, handling request routing, resource allocation, backpressure and response reuse while leaving model execution to the inference backend.

Built with Go's standard library and Ollama as the initial inference backend.

## Architecture

```mermaid
flowchart TD
    C[Client] --> G[Inference Gateway]
    G --> P[Request Validation]
    P --> CA{Response Cache}
    CA -->|HIT| C
    CA -->|MISS / Bypass| T[Token Admission Control]
    T --> S[Worker Scheduler]
    S <--> R[Worker Registry]
    H[Health Checker] --> R
    S <-->|At Capacity| Q[Bounded Waiting Queue]
    S --> W1[Worker 1]
    S --> W2[Worker 2]
    S --> W3[Worker N]
    W1 --> RH[Response Handler]
    W2 --> RH
    W3 --> RH
    RH -->|SSE / JSON| C
    RH -->|Eligible Response| CA
    RH --> U[Token Reconciliation]
```

## Features

### Routing & Scheduling

- Model-aware and health-aware worker selection.
- Least-active-request load balancing.
- Atomic worker acquisition with configurable concurrency limits.
- Periodic health checks and worker recovery detection.
- Bounded, event-driven waiting with backpressure and cancellation.

### Token-Aware Resource Management

- Concurrency-safe token bucket with lazy replenishment.
- Estimated input and maximum output token reservation.
- Reservation refunds on failed worker acquisition.
- Actual usage reconciliation and token debt accounting.

### Exact Response Caching

- SHA-256 hashing of complete request bodies.
- Configurable TTL, capacity and response-size limits.
- Lazy expiration and expired-first eviction.
- Concurrency-safe storage with byte-slice isolation.
- Explicit client opt-in with HIT/MISS response headers.
- Cache hits bypass token reservation, scheduling and inference.

### HTTP & Streaming

- OpenAI-compatible `/v1/chat/completions` endpoint.
- Incremental SSE streaming with explicit flushing.
- Client cancellation propagation through Go contexts.
- Upstream status and header forwarding.

## Quickstart

**Prerequisites:** Go and [Ollama](https://ollama.com/).

```bash
git clone https://github.com/Anshit-Gupta/AI-Inference-Gateway.git
cd AI-Inference-Gateway

ollama pull llama3.2:3b
```

Ensure Ollama is running and configure `config.json` with your worker URLs, concurrency limits, token budget and cache settings.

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
      "role": "user",
      "content": "Explain how databases work."
    }
  ],
  "max_tokens": 256,
  "stream": false
}
```

Send a request with caching enabled:

```bash
curl -i -H "Content-Type: application/json" -H "X-Cache-Enabled: true" -d "@request.json" http://localhost:8080/v1/chat/completions
```

The first eligible request returns `X-Cache: MISS`. Repeating the same request before expiration returns `X-Cache: HIT`.

For streaming, set `"stream": true` and use `curl -N`.

On Windows PowerShell, use `curl.exe`.

## Benchmarks

### Scheduling & Backpressure

Tested with three mock workers, one concurrent request per worker, three-second simulated inference latency, ten waiting slots and a ten-second acquisition timeout.

| Concurrent Requests | Completed | Rejected | Total Time |
| ---: | ---: | ---: | ---: |
| 6 | 6 | 0 | 6.03s |
| 15 | 12 | 3 | 12.04s |
| 20 | 12 | 8 | 12.02s |

These results demonstrate scheduling and overload behavior under simulated workloads, not GPU inference throughput. Tests were conducted before token-based admission control was introduced.

### Response Cache Validation

Tested using Ollama with `llama3.2:3b`.

| Request | Cache Status | Execution |
| :--- | :--- | :--- |
| Initial request | MISS | Inference |
| Identical request | HIT | Cached response |
| Identical request | HIT | Cached response |
| Modified request | MISS | Inference |

Cache hits returned identical completion IDs, timestamps, content and usage metadata without executing inference again.

Controlled latency and throughput benchmarks are planned.

## Project Structure

```text
.
├── cmd/
│   ├── gateway/       # Gateway entry point
│   └── mockworker/    # Simulated inference backend
├── internal/
│   ├── cache/         # Response caching and eviction
│   ├── config/        # Configuration loading
│   ├── gateway/       # HTTP handling and streaming
│   ├── ratelimit/     # Token estimation and accounting
│   └── worker/        # Registry, health and scheduling
├── config.json
└── go.mod
```

## Testing

```bash
go test ./...
go test -race ./...
```

Includes tests for token accounting, concurrent admission, cache expiration, eviction and response ownership.

## Current Limitations

- Heuristic token estimation rather than model-specific tokenization.
- Global token budget and non-FIFO request waiting.
- No actual usage reconciliation for streaming responses.
- In-memory exact response cache without tenant isolation.
- Concurrent identical cache misses may execute independently.
- KV-cache management remains the responsibility of the inference backend.

## Roadmap

- [x] HTTP forwarding and SSE streaming
- [x] Model-aware routing and health monitoring
- [x] Capacity-aware scheduling and backpressure
- [x] Token-based admission control
- [x] Token refunds and usage reconciliation
- [x] Exact response caching
- [ ] Prefix-aware worker routing
- [ ] Observability and inference metrics
- [ ] Controlled latency, TTFT and throughput benchmarks

---

<div align="center">

**Inference Routing · Resource Management · LLM Serving Infrastructure**

`Go` · `Distributed Systems` · `AI Infrastructure`

</div>
