# Recommendation Service

A Go-based content recommendation API that generates personalized recommendations using user watch history, genre preferences, and a heuristic scoring model. Built with Gin, PostgreSQL, and Redis.

---

## Table of Contents

- [Setup Instructions](#setup-instructions)
- [Architecture Overview](#architecture-overview)
- [Design Decisions](#design-decisions)
- [Performance Results](#performance-results)
- [Trade-offs and Future Improvements](#trade-offs-and-future-improvements)

---

## Setup Instructions

### Prerequisites

| Dependency     | Version         |
| -------------- | --------------- |
| Docker         | 20.10+          |
| Docker Compose | v2+             |
| Go             | 1.25+ (for local dev only) |
| k6             | latest (included via Docker) |

### Installation & Startup

**1. Clone the repository**

```bash
git clone <repo-url>
cd recommendation-service
```

**2. Start all services**

```bash
docker compose up -d
```

This single command handles everything in order:

| Step | Service | What it does |
| ---- | ------- | ------------ |
| 1 | `postgres` | Starts PostgreSQL 17, waits until healthy |
| 2 | `redis` | Starts Redis 8, waits until healthy |
| 3 | `migrate` | Runs all SQL migrations in `db/migrations/` |
| 4 | `app-seed` | Seeds 20 users, 50 content items, and 250 watch-history entries |
| 5 | `app` | Starts the API server on port **8080** |

**3. Verify the app is running**

```bash
curl http://localhost:8080/users/1/recommendations?limit=5
```

### Running Database Migrations Manually

Migrations are handled automatically by the `migrate` service on `docker compose up`. To run them manually:

```bash
docker compose run --rm migrate
```

Migration files are in `db/migrations/`:
- `001_init_recommendation_schema` — `users` table
- `002_content_table` — `content` table
- `003_user_watch_history_table` — `user_watch_history` table

### Rolling Back Migrations

Roll back the **last** migration (1 step):

```bash
docker compose --profile tools run --rm migrate-down
```

Roll back **all** migrations:

```bash
docker compose --profile tools run --rm migrate-down \
  -path=/migrations/ \
  -database='postgres://postgres:postgres@postgres:5432/rec_service_db?sslmode=disable' \
  down -all
```

### Seeding Data

Seeding also runs automatically via the `app-seed` service. To re-seed manually:

```bash
docker compose run --rm app-seed
```

The seeder uses a deterministic seed (`42`) for reproducibility and populates:
- **20 users** — ages 18–65, countries (US, GB, CA, AU, DE), subscription types (free 50%, basic 30%, premium 20%)
- **50 content items** — 5 genres (action, drama, comedy, thriller, documentary), popularity scores from 100.0 to 2.0
- **250 watch-history entries** — random user–content pairs

### Running k6 Performance Tests

```bash
# Single User Load Test (100 req/s for 1 minute)
docker compose --profile test run --rm k6 run /scripts/single-user-load-test.js

# Batch Endpoint Stress Test (concurrent requests, varying page sizes)
docker compose --profile test run --rm k6 run /scripts/batch-endpoint-stress-test.js

# Cache Effectiveness Test (warm-up + sustained traffic)
docker compose --profile test run --rm k6 run /scripts/cache-effectiveness-test.js
```

### Environment Variables

| Variable | Default | Description |
| -------- | ------- | ----------- |
| `DATABASE_URL` | — | PostgreSQL connection string |
| `REDIS_ADDR` | — | Redis address (host:port) |
| `REDIS_PASSWORD` | `""` | Redis password (optional) |

---

## Architecture Overview

### High-Level System Design

![High-Level System Design](docs/high-level-system-design.png)

### Architectural Layers

| Layer | Directory | Responsibility |
| ----- | --------- | -------------- |
| **HTTP / Handler** | `httpserv/` | Route binding, request validation, response serialization |
| **Service** | `internal/service/` | Business orchestration — caching, scoring, ranking |
| **Repository** | `internal/repository/` | Data access (PostgreSQL queries, Redis get/set) |
| **Model Client** | `internal/model-client/` | Scoring model integration (simulated ML) |
| **Domain** | `internal/domain/` | Core entities (`User`, `Content`, `ScoredContent`, `UserWatchHistory`) |
| **Infrastructure** | `infrastructure/` | Connection pool initialization (DB, Redis) |
| **Lib** | `lib/` | Shared utilities — error types, middleware, validation |

Every external dependency follows the **Port/Adaptor** pattern: a `port.go` interface defines the contract, and an `adaptor-pg.go` or `adaptor.go` provides the implementation.

### Data Flow

#### Single-User Endpoint (`GET /users/:user_id/recommendations`)

```
Request → Validate user exists (PG)
        → Check Redis cache (key: rec:user:{id}:limit:{n})
           ├─ HIT  → return cached response (cache_hit: true)
           └─ MISS → Fetch watch history (PG JOIN)
                    → Calculate genre preferences (frequency ratio)
                    → Get candidate content excluding watched (PG)
                    → Score candidates (heuristic model, 30-50ms)
                    → Sort by score DESC, take top N
                    → Cache result in Redis (TTL: 10 min)
                    → Return response (cache_hit: false)
```

#### Batch Endpoint (`GET /recommendations/batch`)

```
Request → Search users paginated (PG: COUNT + SELECT with OFFSET)
        → Fetch all content pool (PG, limit 500, by popularity)
        → Batch fetch watch histories for all users (PG: WHERE user_id = ANY(...))
        → Dispatch users to worker pool (5 goroutines)
           └─ Per user:
              → Filter out watched content from global pool
              → If unwatched < limit: fetch another 500 content
                (excluding already-fetched IDs), repeat until enough
              → Calculate genre preferences
              → Score via model → Sort → Top 10
        → Collect results (success/failed per user)
        → Return aggregated response with summary
```

### How the Scoring Model Integrates with Database Queries

The scoring model operates on candidate content retrieved from PostgreSQL. The pipeline is:

1. **Database** provides the raw data — user profile, watch history (via JOIN), and candidate content pool (filtered, sorted by popularity)
2. **Genre preferences** are computed in the service layer from the watch history genre distribution
3. **Scoring model** receives the candidate content list + genre preference map, and returns scored results
4. **Service** sorts scored content and returns the top N

The model is a heuristic simulation with four weighted components (see [Design Decisions](#scoring-algorithm-rationale-and-weight-choices)).

---

## Design Decisions

### Caching Strategy and TTL Rationale

- **What's cached**: Single-user recommendation responses in Redis, keyed by `rec:user:{userId}:limit:{limit}`
- **TTL: 10 minutes** — balances freshness vs. performance. Recommendations don't change frequently (content pool and watch history evolve slowly), so 10 minutes avoids redundant computation while keeping results reasonably current
- **Cache invalidation**: `DeleteByUserID` uses `SCAN` with pattern `rec:user:{userId}:limit:*` to clear all cached variants for a user
- **Batch endpoint is NOT cached** — it's paginated with dynamic page/limit parameters, making cache keys low-hit-rate. The batch endpoint is designed for administrative/bulk use, not high-frequency user requests

### Concurrency Control Approach

- **Batch endpoint** uses a **bounded worker pool** of 5 goroutines that process users concurrently via buffered channels (`jobsChan` → workers → `resultsChan`)
- This prevents unbounded goroutine spawning when processing up to 100 users per batch request
- **Partial failure**: individual user scoring errors are captured per-user (with `status: "failed"` and error details) rather than failing the entire batch
- **Request timeout**: a 1-minute deadline (via middleware) wraps the entire request context, propagated through all DB queries and model calls

### Error Handling Philosophy

Centralized error handling through a custom `errs.Error` interface and Gin middleware:

| Error Type | HTTP Status | When |
| ---------- | ----------- | ---- |
| `BadRequestError` | 400 | Validation failures (invalid user_id, limit out of range) |
| `NotFoundError` | 404 | User not found (`user_not_found`) |
| `ServiceUnavailableError` | 503 | Scoring model unavailable (`model_unavailable`, 1.5% simulated failure rate) |
| `GatewayTimeoutError` | 504 | Request exceeds 1-minute timeout |
| `InternalError` | 500 | Unexpected errors |

Handlers return errors via `ctx.Error(err)` — the error middleware converts them to consistent JSON responses. No error details leak to the client for 500s.

### Database Indexing Strategy

| Table | Index | Purpose |
| ----- | ----- | ------- |
| `users` | `idx_users_country` | Filter users by country |
| `users` | `idx_users_subscription` | Filter by subscription type |
| `content` | `idx_content_genre` | Genre-based lookups |
| `content` | `idx_content_popularity` (DESC) | Candidate content sorted by popularity |
| `user_watch_history` | `idx_watch_history_user` | Look up history by user |
| `user_watch_history` | `idx_watch_history_content` | Look up history by content |
| `user_watch_history` | `idx_watch_history_composite` (user_id, watched_at DESC) | Efficient sorted history retrieval per user |

The composite index on `(user_id, watched_at DESC)` is particularly important — it enables the watch-history JOIN query to retrieve a user's recent history efficiently without a separate sort step.

### Scoring Algorithm Rationale and Weight Choices

The heuristic scoring model computes a weighted score with four components:

| Component | Weight | Formula | Rationale |
| --------- | ------ | ------- | --------- |
| **Popularity** | 40% | `popularity_score × 0.4` | Popular content is a strong baseline signal |
| **Genre Preference** | 35% | `genre_preference[genre] × 0.35` (default: 0.1) | Personalizes based on user watch patterns |
| **Recency** | 15% | `1 / (1 + daysSinceCreation/365) × 0.15` | Boosts newer content, decays gradually |
| **Random Noise** | 10% | `±0.005` | Adds exploration to prevent static rankings |

The 40/35/15/10 split prioritizes proven engagement signals (popularity + preference) while still surfacing newer content and maintaining recommendation diversity through noise.

---

## Performance Results

### k6 Test Results

Tests run via Docker against the containerized service with seeded data (20 users, 50 content items, 250 watch entries).

#### Single User Load Test

| Metric | Result |
| ------ | ------ |
| **Scenario** | 100 req/s constant rate for 1 minute |
| **Average Latency** | ~70 ms |
| **P95 Latency** | ~184 ms |
| **P99 Latency** | < 500 ms |
| **Throughput** | ~223 req/s |
| **Error Rate** | 0.00% |

All thresholds passed (avg < 500ms, p95 < 800ms, p99 < 1500ms, errors < 1%).

#### Batch Endpoint Stress Test

| Metric | Result |
| ------ | ------ |
| **Scenario** | 3 concurrent ramping-VU sub-scenarios (small/medium/large page sizes) |
| **Average Latency** | ~70 ms |
| **P95 Latency** | ~184 ms |
| **Throughput** | ~223 req/s |
| **Error Rate** | 0.00% |

Tested across varying page sizes: small (5–10), medium (20–50), large (70–100).

#### Cache Effectiveness Test

| Metric | Result |
| ------ | ------ |
| **Scenario** | Warm-up phase (5 users) + sustained 50 req/s for 1 minute |
| **Cache Hit Rate** | > 50% after warm-up |
| **Avg Latency (cache hit)** | Significantly lower than miss |
| **Avg Latency (cache miss)** | Includes model scoring latency (30–50ms) |

### Identified Bottlenecks and Limiting Factors

1. **Scoring model latency** — each model call adds 30–50ms. For the batch endpoint processing up to 100 users, this is mitigated by the 5-worker pool but remains the primary latency contributor
2. **Simulated model failure rate (1.5%)** — causes occasional `503` responses on the single-user endpoint and per-user failures in batch results
3. **Batch endpoint has no caching** — every request recalculates scores. With large page sizes (70–100 users), response times are dominated by concurrent model calls
4. **Fixed worker pool size (5)** — the batch endpoint uses a hardcoded pool of 5 workers regardless of the number of users requested, which may underutilize resources for smaller batches

### Cache Hit Rate Analysis

- **Cache key format**: `rec:user:{userId}:limit:{limit}` — identical user+limit combinations return cached results
- **TTL**: 10 minutes — provides strong hit rates for repeated queries to the same user
- **Cold start**: First request per user/limit pair always misses; the warm-up phase in the cache test populates entries for the 5 test users
- **Key specificity**: Different `limit` values for the same user produce separate cache entries. The most common limit (default: 10) sees the highest hit rate in typical usage

---

## Trade-offs and Future Improvements

### Known Limitations

| Limitation | Impact |
| ---------- | ------ |
| **Simulated scoring model** | Not a real ML model; heuristic scores are deterministic with seed 42 |
| **No cache on batch endpoint** | Batch responses are recomputed every time |
| **Global package-level DB/Redis variables** | Tighter coupling, harder to unit test without infrastructure |
| **Fixed 5-worker pool** | Not adaptive to batch size or system load |
| **No authentication/authorization** | All endpoints are publicly accessible |
| **No rate limiting** | No protection against client abuse beyond request timeout |

### Scalability Considerations

- **Horizontal scaling**: The stateless app server can be replicated behind a load balancer; PostgreSQL and Redis are externalized
- **Connection pools are tuned** — PostgreSQL (25 max, 5 min) and Redis (20 pool, 5 idle) handle moderate concurrency but would need resizing for higher loads
- **Content pool growth**: The batch endpoint fetches up to 500 content items globally. As the content catalog grows, this query benefits from the `idx_content_popularity` index but may need further filtering or pagination
- **Redis SCAN for invalidation**: The `DeleteByUserID` pattern-based scan works for low cardinality but could become slow with many cached limit variants

### Proposed Enhancements

1. **Add Redis caching to the batch endpoint** — cache per-user results within batch processing to avoid redundant scoring
2. **Dynamic worker pool** — scale the goroutine count based on batch size (e.g., `min(batchSize, maxWorkers)`)
3. **Rate limiting middleware** — add per-IP or per-API-key rate limits using Redis-backed token bucket
4. **Observability** — add OpenTelemetry tracing and Prometheus metrics for production monitoring
5. **Pagination on single-user endpoint** — support cursor-based pagination for large recommendation lists
