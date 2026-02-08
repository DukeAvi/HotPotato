set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../.."
raw=$(mktemp -d "benchmarks/results/raw/$(date -u +%Y%m%dT%H%M%SZ)-${1:-run}-XXXX")
ready() {
  curl --fail --silent --output /dev/null --retry 30 --retry-delay 1 --retry-all-errors "http://127.0.0.1:$1/health"
}
load() {
  local label=$1 port=$2 connections=${3:-64} duration=${4:-30s}
  ready "$port"
  wrk --latency -t2 -c"$connections" -d"$duration" -s benchmarks/workloads/request.lua "http://127.0.0.1:$port/" | tee "$raw/$label.txt"
}
metrics() {
  curl -fsS http://127.0.0.1:8080/metrics > "$raw/$1.prom"
}
