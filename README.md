# HotPotato

A Layer 7 HTTP load balancer written in Go, with a pooled transport and six
routing algorithms. The balancer and sample backend use the standard library.

## Run locally

With Go 1.22 or newer, start each command in a separate terminal:

```sh
go run ./cmd/backend -listen :9000
go run ./cmd/backend -listen :9001 -latency 20ms -jitter 5ms
go run ./cmd/balancer -config configs/local.json
```

Send a request with `curl -i localhost:8080/payload`. Counters, active requests
and backend health are at `/metrics`. Pass `-pprof` to expose `/debug/pprof/`
on the same listener. The backend also accepts `-error-rate` (0–1), `-size`
(bytes) and `-gray` (delay normal traffic while health stays fast).

## Configuration

Each backend needs an HTTP(S) origin and a `weight` from 1 to 1000. Choose
`round_robin` (default), `weighted`, `random`, `least_active`, `two_choices`
or `consistent_hash` in `algorithm`. Send `X-Hash-Key` for explicit affinity.

`listen` defaults to `:8080`. Duration fields take strings like `250ms`:
`timeout` (5s across attempts), `dial_timeout` (1s), `idle_timeout` (90s),
`health_interval` (2s), `shutdown_timeout` (10s) and `slow_start` (0s).
See [request handling](docs/architecture.md) for retry and recovery behavior.

## Reproduce a comparison

From the repo root, use Docker with Compose v2, Bash, curl and wrk. Install k6
for the spike and Python 3 with matplotlib for plots.

```sh
make bench-baseline
make bench
make bench-competitors
make report plots
docker compose --profile competitors down
```

Or select `bench-nginx`, `bench-haproxy` or `bench-traefik`. Each run writes
under `benchmarks/results/raw/`. The summary CSV goes in `results/processed/`
under `benchmarks/`, and the chart in `benchmarks/plots/`.

Run `make experiment-NAME` with `potato`, `black-friday`, `failover`,
`slow-backend`, `david`, `overnight`, `allocations`, `thundering-herd`,
`fairness`, `overhead` or `saturation`. The overnight run lasts eight hours.
`make profile-cpu`, `make profile-memory` and `make profile-mutex` capture
profiles under `benchmarks/profiles/` while traffic is running.

[Benchmark notes](docs/methodology.md) · [MIT license](LICENSE)
