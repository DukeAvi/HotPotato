#!/usr/bin/env bash
source "$(dirname "$0")/common.sh"
case "$1" in
  baseline) service=backend1; port=9000 ;;
  balancer) service=balancer; port=8080 ;;
  nginx) service=nginx; port=8081 ;;
  haproxy) service=haproxy; port=8082 ;;
  traefik) service=traefik; port=8083 ;;
  *) exit 2 ;;
esac
docker compose up -d --build "$service"
load "$1" "$port"
