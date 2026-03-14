# HotPotato

HotPotato is a Layer 7 HTTP load balancer built with the Go standard library.

## Features

- Six schedulers, including weighted round robin and consistent hashing.
- Active health checks, passive failure detection and slow start for recovering backends.
- Pooled connections, configurable timeouts and graceful shutdown.

## Quick start

Requires Go 1.22 or newer. Run each command in its own terminal:

```sh
go run ./cmd/backend -listen :9000
go run ./cmd/backend -listen :9001 -latency 20ms -jitter 5ms
go run ./cmd/balancer -config configs/local.json
```

Send a request with `curl -i localhost:8080/payload`. The `/metrics` endpoint exposes `hotpotato_requests_total`, `hotpotato_retries_total`, `hotpotato_unavailable_total`, `hotpotato_backend_up`, `hotpotato_active_requests` and `hotpotato_backend_attempts_total`.

Run `go run ./cmd/balancer -help` or `go run ./cmd/backend -help` for flags; `-pprof` is meant for local profiling.

## Configuration

```json
{ "backends": [
    { "url": "http://localhost:9000", "weight": 1 },
    { "url": "http://localhost:9001", "weight": 1 }
] }
```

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

Each backend needs an HTTP or HTTPS origin and a weight from 1 to 1000. `consistent_hash` uses `X-Hash-Key`, falling back to the client IP.
[Idempotent requests may be retried once on another healthy backend](docs/architecture.md).

## Benchmarks

Requires Docker with Compose v2, Bash, curl and wrk. The spike test uses k6, and plots need Python 3 with matplotlib.

```sh
make bench-baseline
make bench
make bench-competitors
make report plots
docker compose --profile competitors down
```

To run a single competitor, use `make bench-nginx`, `make bench-haproxy` or `make bench-traefik`.
`WARMUP` sets the wrk warmup (default `5s`, `0s` skips it), `DURATION` the default run length (`30s`), and `SAMPLE_INTERVAL` the overnight metrics interval in seconds (`60`). See [methodology](docs/methodology.md).

## Experiments

Run `make experiment-<name>` for a scenario below, or `make experiment-allocations` for request-path allocations.

| Name | Scenario |
|------|----------|
| `potato` | One slow backend alongside two fast ones |
| `slow-backend` | Slow payloads from a backend with a fast health check |
| `black-friday` | Staged traffic spike with k6 |
| `failover` | Stop and restart one backend under load |
| `david` | Compare CPU and memory limits on the balancer |
| `overnight` | Eight hours of load with periodic metrics samples |
| `thundering-herd` | Bring two backends back during a burst |
| `fairness` | Compare schedulers with a 200ms delay on every tenth request |
| `overhead` | Direct backend versus proxied requests |
| `saturation` | Client concurrency sweep from 4 to 256 connections |

`make profile-cpu`, `make profile-memory` and `make profile-mutex` capture profiles during traffic.

## Future improvements

- Latency-aware health probes
- TLS termination

## License

[MIT](LICENSE)
