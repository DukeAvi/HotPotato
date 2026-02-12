#!/usr/bin/env bash
source "$(dirname "$0")/common.sh"
case "$1" in
  cpu) endpoint='profile?seconds=15' ;;
  memory) endpoint='heap' ;;
  mutex) endpoint='mutex?seconds=15' ;;
  *) exit 2 ;;
esac
PROFILE=true docker compose up -d --build balancer
trap 'PROFILE=false docker compose up -d balancer' EXIT
ready 8080
load profile-load 8080 64 25s &
traffic=$!
sleep 3
file="benchmarks/profiles/$(basename "$raw").pprof"
curl -fsS "http://127.0.0.1:8080/debug/pprof/$endpoint" -o "$file"
wait "$traffic"
