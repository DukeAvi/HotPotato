#!/usr/bin/env bash
source "$(dirname "$0")/../scripts/common.sh"
scenario=$1
stack() {
  docker compose up -d --build balancer
  ready 8080
}
restore() {
  unset BACKEND_DELAY GRAY HP_CONFIG
  docker compose up -d balancer
}
case "$scenario" in
  potato|slow-backend)
    export BACKEND_DELAY=150ms GRAY=false
    if [[ $scenario == slow-backend ]]; then export GRAY=true; fi
    trap restore EXIT
    stack
    metrics before
    load "$scenario" 8080
    metrics after ;;
  black-friday)
    stack
    k6 run --summary-export="$raw/spike.json" benchmarks/workloads/spike.js | tee "$raw/spike.log" ;;
  *) exit 2 ;;
esac
