# Benchmark notes

Use the same host, engine version, CPU allocation and backend payload for a
comparison. Record the commit, image digests, WSL limits and tool versions.
Run one target at a time. Each measured wrk run is preceded by a warmup
(`WARMUP`, skipped with `0s`). Repeat the invocation with the same concurrency
and duration to observe run-to-run variation.

All four proxies use equal-weight round robin, persistent HTTP connections
and no access log. Configs target a 1s dial timeout, 5s response timeout and
90s keep-alive where supported. Idle-pool scope, timeout semantics, health
checks and retry behavior differ between implementations. The host generator
shares CPU with the services; check its headroom before interpreting a plateau.

wrk records throughput, latency percentiles and socket errors. Compare errors
and non-2xx counts before comparing latency. The spike uses staged k6 clients.
For fairness, subtract the before counters from the after counters per backend.
The overhead pair compares one direct backend to the full three-backend pool.
Raw files are per invocation; the CSV and plots summarize wrk output only.
