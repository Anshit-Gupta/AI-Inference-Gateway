<div align="center">

# AI Inference Gateway

**One endpoint. Multiple inference workers. Built in Go.**

A lightweight gateway for routing, streaming and managing LLM inference requests.

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Ollama](https://img.shields.io/badge/Ollama-111111?style=for-the-badge&logo=ollama&logoColor=white)
![API](https://img.shields.io/badge/API-OpenAI_Compatible-10A37F?style=for-the-badge)
![Status](https://img.shields.io/badge/Status-In_Development-F59E0B?style=for-the-badge)

[Architecture](#architecture) · [Features](#current-capabilities) · [Quickstart](#quickstart) · [Roadmap](#roadmap)

</div>

---

## Overview

An inference gateway sits between applications and the infrastructure running their language models. Instead of connecting directly to individual inference servers, clients communicate through a single endpoint.

This project explores the infrastructure behind LLM serving: streaming, worker discovery through configuration, health monitoring, intelligent request routing, load balancing and resource management.

Built from scratch using Go's standard library, with Ollama as the initial inference backend.

> **Work in progress:** The forwarding and worker management foundations are implemented. Intelligent routing and scheduling are next.

## Architecture

```mermaid
flowchart LR
    C[Client] -->|HTTP / JSON| G[Go Inference Gateway]
    G -->|Lookup| R[Worker Registry]
    H[Periodic Health Checker] -->|Update health| R
    F[config.json] -->|Startup configuration| R
    H -.->|GET /api/tags| W[Ollama Worker]
    G -->|Forward request| W
    W -->|JSON / SSE| G
    G -->|JSON / SSE| C
```

The gateway currently forwards requests to a configured worker. The registry supports multiple worker definitions; model-aware selection and load balancing are not implemented yet.

## Current capabilities

| Component | Implementation |
| :--- | :--- |
| HTTP gateway | Forwards chat completion requests to an inference backend |
| API compatibility | OpenAI-compatible `/v1/chat/completions` endpoint |
| SSE streaming | Incremental response forwarding with explicit flushing |
| Non-streaming inference | Standard JSON response forwarding |
| Cancellation | Propagates client cancellation through request contexts |
| HTTP forwarding | Preserves upstream status codes and forwards headers, removing common hop-by-hop headers |
| Worker registry | In-memory registry with worker IDs, URLs, supported models and health state |
| Configuration | JSON-based worker and port configuration |
| Health monitoring | Periodic availability probes with timeouts and automatic recovery detection |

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

Ensure Ollama is running. If it is not already running, start it with `ollama serve` in a separate terminal.

### 3. Configure the gateway

Create or update `config.json` in the repository root:

```json
{
  "port": 8080,
  "workers": [
    {
      "id": "worker-1",
      "url": "http://localhost:11434",
      "models": ["llama3.2:3b"]
    }
  ]
}
```

### 4. Start the gateway

```bash
go run ./cmd/gateway
```

### 5. Send an inference request

Create a `request.json` file:

```json
{
  "model": "llama3.2:3b",
  "messages": [
    { "role": "user", "content": "Explain how reverse proxies work." }
  ],
  "stream": true
}
```

```bash
curl -N -H "Content-Type: application/json" -d "@request.json" http://localhost:8080/v1/chat/completions
```

On Windows PowerShell, use `curl.exe` instead of `curl`.

Set `stream` to `false` to receive a non-streaming JSON response.

## Project structure

```text
.
├── cmd/
│   └── gateway/          # Application entry point
├── internal/
│   ├── config/           # Configuration loading
│   ├── gateway/          # HTTP forwarding and SSE streaming
│   └── worker/           # Worker registry and health monitoring
├── config.json
├── go.mod
└── README.md
```

## Roadmap

### 01 — Gateway foundations

- [x] HTTP inference forwarding
- [x] Streaming and non-streaming responses
- [x] Context cancellation
- [x] Worker registry and configuration
- [x] Periodic worker health checks

### 02 — Intelligent routing

- [ ] Extract requested model from incoming requests
- [ ] Model-aware worker selection
- [ ] Health-aware routing
- [ ] Least-active-request load balancing
- [ ] Concurrency-safe request accounting

### 03 — Resource management

- [ ] Bounded request queues and backpressure
- [ ] Token-aware rate limiting
- [ ] Request/response caching where appropriate
- [ ] Timeout policies and failure handling

### 04 — Observability & evaluation

- [ ] Request, latency and worker utilization metrics
- [ ] Time to first token (TTFT) and streaming performance
- [ ] Concurrent load tests and routing benchmarks
- [ ] Controlled SSE buffering and flushing tests

## Design notes

- **Streaming first:** responses are forwarded incrementally rather than buffered in full.
- **Explicit dependencies:** the gateway receives its worker registry at initialization.
- **Separate health probes:** lightweight availability checks use a dedicated HTTP client with a timeout.
- **Backend abstraction:** Ollama is the initial backend; broader inference-engine support is a future possibility.

### Current limitations

Worker selection is temporary and does not yet account for health, requested model or active requests. Health probes verify server availability, not model readiness. The gateway is a development prototype, not a production-ready or fully OpenAI-compatible service.

---

<div align="center">

**Building the infrastructure between applications and language models.**

`Go` · `Distributed Systems` · `AI Infrastructure`

</div>
