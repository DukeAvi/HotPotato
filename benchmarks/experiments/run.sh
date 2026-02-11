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
  failover)
    stack
    trap 'docker compose start backend2' EXIT
    (sleep 8; docker compose stop backend2; sleep 8; docker compose start backend2) &
    change=$!
    load failover 8080 64 40s
    wait "$change"
    metrics recovered ;;
  david)
    stack
    id=$(docker compose ps -q balancer)
    read -r cpu memory swap < <(docker inspect -f '{{.HostConfig.NanoCpus}} {{.HostConfig.Memory}} {{.HostConfig.MemorySwap}}' "$id")
    original=$(awk -v cpu="$cpu" 'BEGIN {print cpu / 1e9}')
    trap 'docker update --cpus="$original" --memory="$memory" --memory-swap="$swap" "$id"' EXIT
    for spec in 'small 0.25 64m' 'large 2 512m'; do
      read -r label cpus mem <<< "$spec"
      docker update --cpus="$cpus" --memory="$mem" --memory-swap="$mem" "$id"
      load "$label" 8080
    done ;;
  overnight)
    stack
    load overnight 8080 64 28800s
    metrics end ;;
  thundering-herd)
    stack
    docker compose stop backend2 backend3
    trap 'docker compose start backend2 backend3' EXIT
    (sleep 5; docker compose start backend2 backend3) &
    change=$!
    load recovery-burst 8080 256 25s
    wait "$change"
    metrics recovered ;;
  fairness)
    trap restore EXIT
    for algorithm in round_robin weighted random least_active two_choices consistent_hash; do
      export HP_CONFIG="$PWD/$raw/$algorithm.json"
      sed "s/round_robin/$algorithm/" configs/compose.json > "$HP_CONFIG"
      stack
      metrics "$algorithm-before"
      load "$algorithm" 8080
      metrics "$algorithm-after"
    done ;;
  overhead)
    stack
    load direct 9000 32
    load proxied 8080 32 ;;
  saturation)
    stack
    for clients in 4 16 32 64 128 256; do
      load "clients-$clients" 8080 "$clients"
    done ;;
  *) exit 2 ;;
esac
