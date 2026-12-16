<div align="center">

# AI Inference Gateway

**One endpoint. Multiple inference workers. Intelligent request scheduling.**

A lightweight LLM inference gateway written in Go, with model-aware routing, capacity-aware scheduling, streaming and token-based resource management.

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Ollama](https://img.shields.io/badge/Ollama-111111?style=for-the-badge&logo=ollama&logoColor=white)
![API](https://img.shields.io/badge/API-OpenAI_Compatible-10A37F?style=for-the-badge)
![Status](https://img.shields.io/badge/Status-In_Development-F59E0B?style=for-the-badge)

[Architecture](#architecture) · [Features](#features) · [Quickstart](#quickstart) · [Benchmarks](#benchmarks) · [Roadmap](#roadmap)

</div>

---

## Overview

Serving LLMs requires more than forwarding HTTP requests. Inference workloads have variable token costs, limited worker capacity and long-lived streaming connections.

AI Inference Gateway provides a unified entry point for managing these workloads across configured inference workers. It routes requests by model availability, balances concurrent inference requests, applies backpressure under load and manages token budgets using actual usage when available.

Built with Go's standard library, with Ollama as the initial inference backend.

## Architecture

```mermaid
flowchart TD
    C[Client] --> G[HTTP Gateway]
    G --> P[Request validation and normalization]
    P --> T[Token estimation and reservation]
    T -->|Budget exceeded| E429[HTTP 429]
    T -->|Admitted| S[Worker scheduler]
    S <-->|Model, health, capacity, active requests| R[Worker registry]
    F[config.json] --> R
    H[Health checker] --> R
    S -->|At capacity| Q[Bounded waiting queue]
    Q -->|Capacity available| S
    Q -->|Full or timeout| RF[Refund reservation]
    S -->|Acquisition failure| RF
    S -->|Acquire| W[Inference worker pool]
    H -.->|Availability probes| W
    W --> J{Response type}
    J -->|JSON| U[Extract usage and reconcile budget]
    J -->|SSE| ST[Incremental streaming]
    U --> O[Client response]
    ST --> O
    U --> L[Release worker slot]
    ST --> L
    RF --> X[Error response]
```

## Features

### Routing and scheduling

- Model-aware routing across configured workers.
- Periodic health checks and automatic detection of worker recovery.
- Least-active-request load balancing among eligible workers.
- Per-worker concurrency limits and atomic worker acquisition.
- Bounded, event-driven request waiting with cancellation and acquisition timeouts.
- Overload rejection when waiting capacity is exhausted.

### Token-aware resource management

- Thread-safe token bucket with lazy replenishment.
- Estimated input tokens and maximum output tokens reserved before scheduling.
- Default output limit normalization when `max_tokens` is omitted.
- Full reservation refunds on failed worker acquisition.
- Actual usage reconciliation for non-streaming responses.
- Token debt accounting when actual consumption exceeds the reservation.

### HTTP and streaming

- OpenAI-compatible chat completions endpoint: `/v1/chat/completions`.
- Incremental SSE forwarding with explicit flushing.
- Non-streaming JSON response forwarding.
- Client cancellation propagated to upstream requests through Go contexts.
- Upstream status and header forwarding with common hop-by-hop headers removed.

## Scheduling and backpressure

Workers are selected according to model support, health, available capacity and active request count. Selection and reservation of a worker slot happen under the same lock.

When compatible workers are busy, requests can wait for capacity instead of immediately failing. Waiting handlers are notified when a worker slot is released, without polling or busy waiting.

| Policy | Current behavior |
| :--- | :--- |
| Worker selection | Least active requests among eligible workers |
| Worker concurrency | Configurable per worker |
| Waiting queue | Up to 10 waiting requests globally |
| Acquisition timeout | 10 seconds |
| Queue full / acquisition timeout | HTTP 503 |
| Unsupported model | HTTP 404 |
| Token budget exceeded | HTTP 429 |

The waiting timeout applies to worker acquisition, not the entire inference request. Waiting is not strictly FIFO.

## Token accounting

Request-count rate limiting treats short prompts and large inference workloads equally. The gateway instead reserves an estimated token budget before a request can occupy scheduling capacity.

```text
Reservation = estimated input tokens + maximum output tokens
Adjustment  = reserved tokens - actual total tokens
```

The token bucket replenishes lazily using elapsed time and a configured refill rate. When usage is reported, the reservation is reconciled against actual consumption.

| Outcome | Accounting behavior |
| :--- | :--- |
| Worker acquisition fails | Refund the full reservation |
| Actual usage below reservation | Refund unused tokens |
| Actual usage above reservation | Charge the difference; allow token debt |
| Usage unavailable or streaming | Retain the original reservation |

A negative balance prevents further admissions until sufficient budget is replenished.

### Real inference example

Observed with `llama3.2:3b` through Ollama:

| Request | Reserved | Actual usage | Adjustment |
| :--- | ---: | ---: | ---: |
| Short prompt, default output limit | 523 | 34 | +489 refund |
| Detailed prompt, 5-token output limit | 20 | 39 | −19 charge |

Input estimation is approximate; reconciliation uses the worker-reported `usage.total_tokens` rather than estimating generated text.

## Quickstart

### Prerequisites

- Go (version specified in `go.mod`)
- [Ollama](https://ollama.com/)

### 1. Clone the repository

```bash
git clone https://github.com/Anshit-Gupta/AI-Inference-Gateway.git
cd AI-Inference-Gateway
```

### 2. Prepare the inference backend

```bash
ollama pull llama3.2:3b
```

Ensure Ollama is running. If necessary, start it in a separate terminal with `ollama serve`.

### 3. Configure the gateway

Create or update `config.json` in the repository root:

```json
{
  "port": 8080,
  "workers": [
    {
      "id": "ollama-1",
      "url": "http://localhost:11434",
      "models": ["llama3.2:3b"],
      "capacity": 1
    }
  ],
  "rate_limit": {
    "capacity": 6000,
    "refill_rate": 100
  }
}
```

| Field | Description |
| :--- | :--- |
| `port` | Gateway listening port |
| `workers[].id` | Unique worker identifier |
| `workers[].url` | Inference server base URL |
| `workers[].models` | Models supported by the worker |
| `workers[].capacity` | Maximum concurrent requests for the worker |
| `rate_limit.capacity` | Maximum token bucket balance |
| `rate_limit.refill_rate` | Tokens replenished per second |

The example budget is illustrative, not a measurement of GPU throughput. Additional workers can be configured with distinct IDs and backend URLs.

### 4. Start the gateway

```bash
go run ./cmd/gateway
```

### 5. Send an inference request

Create `request.json`:

```json
{
  "model": "llama3.2:3b",
  "messages": [
    { "role": "user", "content": "Explain how reverse proxies work." }
  ],
  "max_tokens": 256,
  "stream": true
}
```

```bash
curl -N -H "Content-Type: application/json" -d "@request.json" http://localhost:8080/v1/chat/completions
```

On Windows PowerShell, use `curl.exe` instead of `curl`.

Set `stream` to `false` for a complete JSON response with usage reconciliation when usage is available. If `max_tokens` is omitted, the gateway defaults it to 512.

## Benchmarks

### Concurrent scheduling and overload behavior

The gateway includes a mock inference worker for testing scheduling independently of GPU performance.

Local test setup: three mock workers, one concurrent request per worker, three-second simulated inference latency, ten waiting slots and a ten-second acquisition timeout.

| Concurrent requests | HTTP 200 | HTTP 503 | Total elapsed |
| ---: | ---: | ---: | ---: |
| 6 | 6 | 0 | 6.03 s |
| 15 | 12 | 3 | 12.04 s |
| 20 | 12 | 8 | 12.02 s |

With 20 concurrent requests, the observed latency distribution was consistent with seven immediate overload rejections, one acquisition timeout and twelve completed requests. The result was reproduced across two runs.

These measurements demonstrate scheduling and backpressure behavior under simulated workloads, not real LLM throughput or GPU performance. They were recorded before token-based admission control was introduced.

### Reproduce the scheduling test

Start three mock workers in separate terminals:

```bash
go run ./cmd/mockworker -port :8081 -id worker-1
go run ./cmd/mockworker -port :8082 -id worker-2
go run ./cmd/mockworker -port :8083 -id worker-3
```

Configure their respective URLs in `config.json`, with the same supported model and capacity of 1 each. Set a sufficiently large token budget to avoid rate limiting during this scheduling test (for example, capacity 100000 and refill rate 1000).

With the gateway running, set `stream` to `false` in `request.json` and use [hey](https://github.com/rakyll/hey):

```bash
hey -n 20 -c 20 -t 30 -m POST -H "Content-Type: application/json" -D request.json http://localhost:8080/v1/chat/completions
```

Run the Go test suite with the race detector:

```bash
go test -race ./...
```

## Project structure

```text
.
├── cmd/
│   ├── gateway/          # Gateway entry point
│   └── mockworker/       # Simulated inference backend
├── internal/
│   ├── config/           # Configuration loading
│   ├── gateway/          # HTTP handling, forwarding, streaming and usage extraction
│   ├── ratelimit/        # Token estimation, bucket accounting and tests
│   └── worker/           # Registry, health checks and scheduling
├── config.json
├── go.mod
└── README.md
```

## Roadmap

- [x] HTTP forwarding and SSE streaming
- [x] Model-aware and health-aware routing
- [x] Least-active-request load balancing
- [x] Capacity-aware scheduling and bounded waiting
- [x] Token-based admission control
- [x] Reservation refunds and non-streaming usage reconciliation
- [ ] Exact response caching
- [ ] Streaming usage reconciliation
- [ ] Worker failure handling and upstream timeout policies
- [ ] Request, queue and worker utilization metrics
- [ ] TTFT, token throughput and controlled streaming benchmarks
- [ ] Explore prefix-aware routing

## Current limitations

- Token estimation uses a character-based heuristic rather than a model-specific tokenizer.
- The token budget is global; per-client authentication and quotas are not implemented.
- Streaming responses retain their estimated reservation; actual streaming usage is not reconciled.
- Non-streaming responses are buffered in memory for usage extraction, without an explicit response-size limit.
- Health checks verify Ollama server availability, not individual model readiness.
- Worker definitions are loaded from static configuration; scheduling uses request counts rather than GPU memory or token workload estimates.
- The gateway implements the chat completions endpoint, not the entire OpenAI API, and is not production-hardened.

---

<div align="center">

**Inference routing · Resource management · LLM serving infrastructure**

`Go` · `Distributed Systems` · `AI Infrastructure`

</div>
