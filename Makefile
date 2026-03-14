.PHONY: build test test-race
build:
	go build -o bin/ ./cmd/...
test:
	go test ./...
test-race:
	go test -race ./...

.PHONY: test-integration test-coverage bench bench-baseline bench-nginx bench-haproxy bench-traefik bench-competitors clean
test-integration:
	go test ./tests/...
test-coverage:
	go test -coverprofile=coverage.out ./...
bench:
	bash benchmarks/scripts/bench.sh balancer
bench-baseline bench-nginx bench-haproxy bench-traefik:
	bash benchmarks/scripts/bench.sh $(@:bench-%=%)
bench-competitors:
	$(MAKE) bench-nginx
	$(MAKE) bench-haproxy
	$(MAKE) bench-traefik
clean:
	rm -f coverage.out bin/balancer bin/backend

EXPERIMENTS := potato slow-backend black-friday failover david overnight thundering-herd fairness overhead saturation
.PHONY: $(addprefix experiment-,$(EXPERIMENTS))
$(addprefix experiment-,$(EXPERIMENTS)):
	bash benchmarks/experiments/run.sh $(@:experiment-%=%)

.PHONY: report plots
report:
	python3 benchmarks/scripts/report.py
plots:
	python3 benchmarks/scripts/report.py --plots

.PHONY: experiment-allocations profile-cpu profile-memory profile-mutex
experiment-allocations:
	@out=$$(mktemp benchmarks/results/raw/allocations-XXXXXX); \
	go test -run '^$$' -bench '^BenchmarkProxy$$' -benchmem ./internal/proxy > "$$out" && cat "$$out"
profile-cpu profile-memory profile-mutex:
	bash benchmarks/scripts/profile.sh $(@:profile-%=%)
