# HotPotato

A Layer 7 HTTP load balancer written in Go using only the standard library. It has six scheduling algorithms, active and passive health checking, automatic failover, and a benchmark harness for comparing it against NGINX, HAProxy and Traefik.

## Features

- Round robin, weighted round robin, random, least active requests, power of two choices and consistent hashing
- Active health checks and passive failure detection, with failover to healthy backends
- Retries on idempotent methods only
- Slow start for recovered backends
- Pooled upstream connections, configurable timeouts, graceful shutdown
- Prometheus-format `/metrics` and optional pprof

## Quick start

Requires Go 1.22 or newer. Run each command in its own terminal:

```sh
go run ./cmd/backend -listen :9000
go run ./cmd/backend -listen :9001 -latency 20ms -jitter 5ms
go run ./cmd/balancer -config configs/local.json
```

Send a request with `curl -i localhost:8080/payload`. Counters, active requests and backend health are exposed at `/metrics`.

The balancer takes two flags:

| Flag | Default | Description |
|------|---------|-------------|
| `-config` | `configs/local.json` | Path to the configuration file |
| `-pprof` | `false` | Serve `/debug/pprof/` on the same listener |

The test backend can be made to misbehave:

| Flag | Default | Description |
|------|---------|-------------|
| `-listen` | `:9000` | Listen address |
| `-latency` | `0` | Base delay added to every response |
| `-jitter` | `0` | Maximum extra random delay |
| `-error-rate` | `0` | Fraction of requests answered with 503 (0 to 1) |
| `-size` | `1024` | Response body size in bytes |
| `-gray` | `false` | Delay real requests while `/health` stays fast |

## Configuration

A minimal config:

```json
{
  "backends": [
    { "url": "http://localhost:9000", "weight": 1 },
    { "url": "http://localhost:9001", "weight": 1 }
  ]
}
```

With every option set:

```json
{
  "listen": ":8080",
  "algorithm": "least_active",
  "timeout": "5s",
  "dial_timeout": "1s",
  "idle_timeout": "90s",
  "health_interval": "2s",
  "shutdown_timeout": "10s",
  "slow_start": "10s",
  "backends": [
    { "url": "http://localhost:9000", "weight": 1 },
    { "url": "http://localhost:9001", "weight": 2 }
  ]
}
```

Unknown fields, trailing JSON and invalid values are rejected at startup. Durations are strings such as `250ms` or `5s`.

| Key | Default | Description |
|-----|---------|-------------|
| `listen` | `:8080` | Listen address, port required |
| `algorithm` | `round_robin` | `round_robin`, `weighted`, `random`, `least_active`, `two_choices` or `consistent_hash` |
| `timeout` | `5s` | Total time across all attempts |
| `dial_timeout` | `1s` | Upstream connect timeout |
| `idle_timeout` | `90s` | Idle upstream connection lifetime |
| `health_interval` | `2s` | Time between active health checks |
| `shutdown_timeout` | `10s` | Grace period for in-flight requests |
| `slow_start` | `0s` | Ramp-up window for recovered backends, `0s` disables it |
| `backends` | required | At least one entry |

Each backend needs a `url` and a `weight` from 1 to 1000. The URL must be an `http` or `https` origin with no path, credentials, query or fragment, and duplicates are rejected.

With `consistent_hash`, the `X-Hash-Key` request header selects the backend. If the header is missing, the client IP is used.

### Retries

A failed request is retried once on a different healthy backend when all of these hold:

- the method is `GET`, `HEAD`, `PUT`, `DELETE`, `OPTIONS` or `TRACE`
- the first attempt failed with a connection error or a 502, 503 or 504
- the request body can be replayed
- the overall `timeout` has not run out

`POST` and `PATCH` are never retried. The backend that failed is marked down. More detail is in [docs/architecture.md](docs/architecture.md).

### Metrics

| Metric | Description |
|--------|-------------|
| `hotpotato_requests_total` | Requests handled |
| `hotpotato_retries_total` | Requests retried on another backend |
| `hotpotato_unavailable_total` | Requests that found no available backend |
| `hotpotato_backend_up` | Whether each backend is up |
| `hotpotato_active_requests` | In-flight requests per backend |
| `hotpotato_backend_attempts_total` | Attempts sent to each backend |

## Benchmarks

Requires Docker with Compose v2, Bash, curl and wrk. The spike test uses k6, and plots need Python 3 with matplotlib.

```sh
make bench-baseline
make bench
make bench-competitors
make report plots
docker compose --profile competitors down
```

To run a single competitor, use `make bench-nginx`, `make bench-haproxy` or `make bench-traefik`. Raw output is written to `benchmarks/results/raw/`, the summary CSV to `benchmarks/results/processed/`, and charts to `benchmarks/plots/`.

## Experiments

Run any experiment with `make experiment-<name>`:

| Name | Scenario |
|------|----------|
| `potato` | Backends with very different speeds |
| `black-friday` | Sudden traffic spikes |
| `failover` | Backends stopped and restored under load |
| `slow-backend` | A backend that passes health checks but responds slowly |
| `david` | Throughput under fixed CPU and memory limits |
| `overnight` | Eight-hour stability run |
| `allocations` | Allocation and GC behaviour on the request path |
| `thundering-herd` | Reintroducing a backend under load |
| `fairness` | Mixed short and long requests |
| `overhead` | Proxied versus direct access |
| `saturation` | Rising request rate until the balancer saturates |

`make profile-cpu`, `make profile-memory` and `make profile-mutex` capture profiles to `benchmarks/profiles/` while traffic is running. See [docs/methodology.md](docs/methodology.md) for how the comparisons are set up.

## Project layout

```
cmd/balancer    load balancer binary
cmd/backend     configurable test backend
internal/       proxy, scheduler, backend, health, config, metrics
tests/          integration and failure tests
benchmarks/     compose files, competitor configs, workloads, scripts
docs/           architecture, methodology
```
