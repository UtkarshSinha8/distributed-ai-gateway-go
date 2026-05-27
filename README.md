# 🚀 Distributed AI Inference Gateway

> A production-oriented, scalable AI inference gateway built in Go — featuring distributed queues, concurrent worker pools, real-time streaming, Redis-backed rate limiting, and a full observability stack with Prometheus and Grafana.

---

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Core Features](#core-features)
- [Setup & Installation](#setup--installation)
- [API Endpoints](#api-endpoints)
- [Observability & Monitoring](#observability--monitoring)
- [Scalability Design](#scalability-design)
- [Engineering Highlights](#engineering-highlights)
- [Future Improvements](#future-improvements)
- [Learning Outcomes](#learning-outcomes)

---

## Overview

This project simulates a **production-grade AI inference gateway** — the kind of backend infrastructure that powers real-world AI platforms. It is built around the principles of distributed systems engineering: asynchronous job processing, concurrent execution, provider abstraction, and deep observability.

Rather than building a simple proxy, this gateway implements the full backend pipeline:
- Incoming API requests are enqueued into **Redis-backed distributed queues**
- Background **goroutine worker pools** consume and process jobs asynchronously
- AI responses are delivered either **synchronously** or via **Server-Sent Events (SSE) streaming**
- Every request is guarded by **distributed rate limiting** and instrumented with **Prometheus metrics**
- Live system health is visible in **Grafana dashboards**

---

## Architecture

### System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        CLIENT                               │
└─────────────────────────┬───────────────────────────────────┘
                          │ HTTP Request
                          ▼
┌─────────────────────────────────────────────────────────────┐
│                   GIN API GATEWAY                           │
│                   (Port :8080)                              │
└─────────────────────────┬───────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────┐
│                  MIDDLEWARE CHAIN                           │
│   ┌──────────────┐  ┌───────────────┐  ┌────────────────┐  │
│   │ Request Log  │→ │ Rate Limiter  │→ │ Prometheus     │  │
│   │ (Structured) │  │ (Redis-backed)│  │ Metrics        │  │
│   └──────────────┘  └───────────────┘  └────────────────┘  │
└─────────────────────────┬───────────────────────────────────┘
                          │
             ┌────────────┴────────────┐
             ▼                         ▼
┌────────────────────┐    ┌───────────────────────┐
│   SYNC HANDLER     │    │   SSE STREAM HANDLER   │
│   POST /chat       │    │   GET /stream          │
└────────┬───────────┘    └────────────┬───────────┘
         │                             │
         ▼                             ▼
┌─────────────────────────────────────────────────────────────┐
│                    REDIS QUEUE                              │
│              (Distributed Job Queue)                        │
└─────────────────────────┬───────────────────────────────────┘
                          │ Jobs dequeued by workers
                          ▼
┌─────────────────────────────────────────────────────────────┐
│              CONCURRENT WORKER POOL                         │
│   ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐  │
│   │ Worker 1 │  │ Worker 2 │  │ Worker 3 │  │ Worker N │  │
│   └──────────┘  └──────────┘  └──────────┘  └──────────┘  │
└─────────────────────────┬───────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────┐
│             AI PROVIDER ABSTRACTION LAYER                   │
│   ┌─────────────────────────────────────────────────────┐   │
│   │              Provider Interface                     │   │
│   └───────────────────┬─────────────────────────────────┘   │
│                       │                                     │
│          ┌────────────┴────────────┐                        │
│          ▼                         ▼                        │
│   ┌─────────────┐        ┌──────────────────┐               │
│   │  OpenRouter │        │  Future Provider  │               │
│   │  Provider   │        │  (Pluggable)      │               │
│   └─────────────┘        └──────────────────┘               │
└─────────────────────────────────────────────────────────────┘
```

### Streaming Flow

```
Client
  │
  │  GET /stream?prompt=<query>
  ▼
SSE Endpoint (Persistent HTTP Connection)
  │
  │  Chunked Transfer Encoding
  ▼
AI Provider (OpenRouter)
  │
  │  Token-by-token streaming response
  ▼
Client receives incremental chunks in real-time
```

### Observability Flow

```
Gin Middleware
  │  Instruments every request
  ▼
Prometheus Metrics (/metrics)
  │  Scraped every 15s
  ▼
Prometheus Server (Port :9090)
  │  Data source
  ▼
Grafana Dashboards (Port :3000)
  │
  ├── HTTP Requests Total
  ├── Queue Jobs Processed
  ├── Rate Limited Requests
  ├── Request Latency (p50/p95/p99)
  └── Goroutine Concurrency
```

---

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go |
| HTTP Framework | Gin |
| Queue / Cache | Redis 7 |
| Concurrency | Goroutines |
| Streaming | Server-Sent Events (SSE) |
| Metrics | Prometheus |
| Dashboards | Grafana |
| AI Provider | OpenRouter API |
| Containerization | Docker |
| Config | `.env` / Environment Variables |

---

## Project Structure

```
ai-gateway/
├── main.go                        # Entry point, graceful shutdown
├── .env                           # API keys and config (gitignored)
├── docker-compose.yml             # Prometheus + Redis + Grafana
│
├── internal/
│   ├── handlers/                  # HTTP request handlers
│   │   ├── chat.go                # POST /chat handler
│   │   └── stream.go              # GET /stream SSE handler
│   │
│   ├── providers/                 # AI provider abstraction
│   │   ├── provider.go            # Provider interface
│   │   └── openrouter.go          # OpenRouter implementation
│   │
│   ├── services/                  # Business logic layer
│   │   └── inference.go           # Inference orchestration
│   │
│   ├── queue/                     # Distributed queue
│   │   ├── queue.go               # Redis queue implementation
│   │   └── worker.go              # Worker pool logic
│   │
│   ├── middleware/                # Middleware chain
│   │   ├── logger.go              # Structured request logging
│   │   ├── ratelimit.go           # Rate limiter integration
│   │   └── metrics.go             # Prometheus instrumentation
│   │
│   ├── metrics/                   # Prometheus metric definitions
│   │   └── metrics.go
│   │
│   ├── limiter/                   # Redis rate limiter
│   │   └── limiter.go
│   │
│   └── models/                    # Shared data models
│       └── models.go
│
└── prometheus.yml                 # Prometheus scrape config
```

---

## Core Features

### 1. Distributed Queue Architecture

AI inference jobs are never processed inline. Incoming requests are serialized and pushed into a **Redis-backed distributed queue**. Background workers consume jobs asynchronously, fully decoupling the API layer from the compute layer — a pattern used in production AI platforms.

### 2. Concurrent Worker Pool

Multiple goroutines run in parallel as persistent workers, each consuming from the shared Redis queue. This enables **horizontal throughput scaling** without blocking on individual inference calls.

### 3. Provider Abstraction Layer

AI providers are hidden behind a Go interface. Swapping providers (OpenRouter → Anthropic → custom model) requires no changes to handlers or business logic — only a new interface implementation.

```go
type AIProvider interface {
    Complete(ctx context.Context, prompt string) (string, error)
    Stream(ctx context.Context, prompt string) (<-chan string, error)
}
```

### 4. Real-Time Streaming via SSE

The `/stream` endpoint establishes a **persistent HTTP connection** and delivers AI responses token-by-token using Server-Sent Events — identical in architecture to ChatGPT's streaming responses.

### 5. Distributed Rate Limiting

Rate limiting is enforced at the middleware layer using Redis as the shared state store. Each client IP is tracked across the distributed system, preventing abuse without relying on in-process memory.

### 6. Full Observability Stack

Custom Prometheus metrics are instrumented at every layer — HTTP, queue, workers, and runtime. Grafana dashboards provide live visibility into the entire system.

**Exposed metrics:**
- `http_requests_total` — request count by endpoint and status
- `http_request_duration_seconds` — latency histograms
- `queue_jobs_processed_total` — worker throughput
- `rate_limited_requests_total` — rate limit enforcement events
- `go_goroutines` — concurrency level

### 7. Graceful Shutdown

The server captures `SIGINT`/`SIGTERM` signals and performs an orderly shutdown — draining in-flight requests and cleanly stopping workers before exit.

---

## Setup & Installation

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- OpenRouter API Key

### 1. Clone the repository

```bash
git clone https://github.com/yourusername/ai-gateway.git
cd ai-gateway
```

### 2. Configure environment variables

```bash
cp .env.example .env
```

```env
OPENROUTER_API_KEY=your_api_key_here
REDIS_ADDR=localhost:6379
PORT=8080
RATE_LIMIT_REQUESTS=10
RATE_LIMIT_WINDOW=60
```

### 3. Start infrastructure (Redis, Prometheus, Grafana)

```bash
docker-compose up -d
```

Verify containers are running:

```bash
docker ps
```

You should see `prometheus`, `redis`, and `grafana` containers active.

> 📸 **Screenshot:** `docker`
>
> ![Docker containers running](./ss/docker.png)

### 4. Run the gateway

```bash
go run main.go
```

### 5. Access services

| Service | URL |
|---|---|
| AI Gateway API | http://localhost:8080 |
| Prometheus | http://localhost:9090 |
| Grafana | http://localhost:3000 |

---

## API Endpoints

### `POST /chat` — Synchronous Inference

Submits a prompt and receives a complete AI response.

```bash
curl -X POST http://localhost:8080/chat?provider=openai \
  -H "Content-Type: application/json" \
  -d '{"prompt": "Explain Redis queues in one sentence"}'
```

**Response:**
```json
{
  "response": "Redis queues are FIFO data structures..."
}
```

**Rate limit exceeded (429):**
```json
{
  "error": "Rate limit exceeded"
}
```

> 📸 **Screenshots:**
>
> ![Rate limit exceeded](./ss/ratelimit.png)
>
> ![Worker processing job](./ss/worker.png)

---

### `GET /stream` — Streaming Inference (SSE)

Opens a persistent HTTP connection and streams the AI response incrementally, token by token.

```bash
curl -N "http://localhost:8080/stream?prompt=Explain%20Redis%20queues"
```

**Response (streamed chunks):**
```
data: Queues

data: are

data: FIFO

data: (First-In-First-Out)

data: data structures...
```

> 📸 **Screenshot:** ![SSE streaming response](./ss/chat_stream.png)

---

### `GET /metrics` — Prometheus Metrics

Exposes all instrumented metrics for Prometheus scraping.

```bash
curl http://localhost:8080/metrics
```

---

## Observability & Monitoring

### Prometheus Metrics

All metrics are instrumented using the official `prometheus/client_golang` library and exposed at `/metrics`. The Prometheus server scrapes this endpoint every 15 seconds.

### Grafana Dashboards

Import the dashboard JSON or manually configure panels pointing to the Prometheus data source at `http://host.docker.internal:9090`.

**Live dashboard panels:**
- **HTTP Requests Total** — cumulative request count over time
- **Queue Jobs Processed** — worker throughput
- **Rate Limited Requests** — rate enforcement visibility
- **Go Goroutines** — concurrency health at runtime

> 📸 **Screenshot:** ![Grafana dashboard](./ss/garfanadashboard.png)

---

## Scalability Design

The gateway is designed with horizontal scalability as a first-class concern:

**Stateless API Layer** — The Gin gateway holds no in-process request state. Multiple instances can run behind a load balancer simultaneously.

**Distributed Queue** — Redis acts as the shared queue broker. Any number of gateway instances can enqueue jobs; any number of worker instances can consume them.

**Distributed Rate Limiting** — Rate limit counters live in Redis, not in-process memory. This means limits are enforced correctly across all instances.

**Worker Pool Scaling** — The worker pool size is configurable. Workers can be scaled independently of the API layer, allowing compute resources to be allocated based on queue depth.

**Provider Abstraction** — The AI provider layer is fully pluggable. Additional models or providers can be added without touching the queue, worker, or middleware layers.

---

## Engineering Highlights

- **Producer-Consumer Pattern** — Full Redis-backed producer-consumer pipeline decoupling ingestion from processing
- **Interface-Driven Design** — Provider abstraction enables zero-friction extensibility
- **Real SSE Streaming** — Persistent HTTP connections with chunked token delivery, not simulated
- **Middleware Chain** — Composable middleware for logging, rate limiting, and metrics — clean separation of cross-cutting concerns
- **Goroutine Worker Pool** — Concurrent workers with controlled lifecycle managed via Go channels
- **Signal Handling** — Production-style graceful shutdown on `SIGINT`/`SIGTERM`
- **Metrics-First Architecture** — Observability instrumented at design time, not bolted on later
- **Containerized Infrastructure** — Full stack orchestrated via Docker Compose for reproducible environments

---

## Future Improvements

- **Circuit Breaker** — Add circuit breaker pattern around AI provider calls to handle upstream failures gracefully
- **Job Retry Logic** — Dead-letter queue for failed inference jobs with configurable retry backoff
- **Multi-Provider Routing** — Intelligent routing between providers based on latency, cost, or model capability
- **Autoscaling Workers** — Dynamically scale worker count based on Redis queue depth metrics
- **JWT Authentication** — Per-user authentication and request attribution
- **WebSocket Support** — Upgrade SSE streaming to bidirectional WebSocket for interactive use cases
- **Distributed Tracing** — Integrate OpenTelemetry for end-to-end request tracing across services
- **Request Caching** — Redis-backed semantic caching for repeated or similar prompts
- **gRPC Interface** — Expose internal service interfaces over gRPC for service-to-service communication

---

## Learning Outcomes

Building this project provided hands-on experience with production backend engineering patterns that are directly applicable to real-world distributed systems:

- Designing **producer-consumer architectures** with Redis as the shared broker
- Writing **concurrent Go** with goroutines, channels, and worker pool patterns
- Building **modular middleware chains** in a production HTTP framework
- Implementing **SSE streaming** over persistent HTTP connections
- Instrumenting **Prometheus metrics** at every layer of the stack
- Containerizing a **multi-service infrastructure** with Docker Compose
- Practicing **interface-based design** for extensible, loosely coupled systems
- Engineering **graceful shutdown** for zero data loss on process termination

---

<p align="center">Built with Go · Redis · Prometheus · Grafana · Docker</p>
