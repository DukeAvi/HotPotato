set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../.."
raw=$(mktemp -d "benchmarks/results/raw/$(date -u +%Y%m%dT%H%M%SZ)-${1:-run}-XXXX")
ready() {
  curl --fail --silent --output /dev/null --retry 30 --retry-delay 1 --retry-all-errors "http://127.0.0.1:$1/health"
}
load() {
  local label="$1" port="$2" connections="${3:-64}" duration="${4:-${DURATION:-30s}}"
  local warmup="${WARMUP:-5s}" script="${WRK_SCRIPT:-benchmarks/workloads/request.lua}"
  local args=(--latency -t2 -c"$connections" -s "$script" "http://127.0.0.1:$port/")
  ready "$port"
  if [[ "$warmup" != 0s ]]; then
    wrk -d"$warmup" "${args[@]}" >/dev/null 2>&1
  fi
  wrk -d"$duration" "${args[@]}" | tee "$raw/$label.txt"
}
metrics() {
  curl -fsS http://127.0.0.1:8080/metrics > "$raw/$1.prom"
}
