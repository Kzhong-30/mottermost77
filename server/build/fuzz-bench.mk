# Fuzz and Benchmark Test Targets
# This file contains targets for fuzz testing and performance benchmarking.

FUZZ_TIME ?= 30s
FUZZ_PKG ?= ./public/model/...
BENCH_PKG ?= ./public/model/...
BENCH_TIME ?= 5s
BENCH_COUNT ?= 5
BENCHSTAT_VERSION ?= latest

.PHONY: fuzz fuzz-run fuzz-verify fuzz-clean bench bench-run bench-compare bench-save-baseline benchstat-install

fuzz: setup-go-work gotestsum ## Runs fuzz tests on the specified package.
	@echo "Running fuzz tests for $(FUZZ_PKG)"
	cd $(ROOT) && $(GO) test -fuzz=. -fuzztime=$(FUZZ_TIME) -v $(FUZZ_PKG)

fuzz-run: setup-go-work ## Runs continuous fuzz testing (for long-running fuzzing).
	@echo "Running continuous fuzz testing for $(FUZZ_PKG)"
	@echo "Press Ctrl+C to stop"
	cd $(ROOT) && $(GO) test -fuzz=. -v $(FUZZ_PKG)

fuzz-verify: setup-go-work ## Verifies existing fuzz corpus without generating new inputs.
	@echo "Verifying fuzz corpus for $(FUZZ_PKG)"
	cd $(ROOT) && $(GO) test -run=Fuzz -v $(FUZZ_PKG)

fuzz-clean: ## Cleans up fuzz crash artifacts.
	@echo "Cleaning up fuzz artifacts"
	find . -type d -name "testdata" -path "*/fuzz/*" -exec rm -rf {} + 2>/dev/null || true
	find . -name "*.crash" -delete 2>/dev/null || true
	find . -name "*.suppress" -delete 2>/dev/null || true

benchstat-install: ## Installs benchstat for benchmark comparison.
	@echo "Installing benchstat"
	$(GO) install golang.org/x/perf/cmd/benchstat@$(BENCHSTAT_VERSION)

bench: setup-go-work benchstat-install ## Runs benchmarks and saves results.
	@echo "Running benchmarks for $(BENCH_PKG)"
	@mkdir -p bench-results
	cd $(ROOT) && $(GO) test -bench=. -benchmem -benchtime=$(BENCH_TIME) -count=$(BENCH_COUNT) -v $(BENCH_PKG) | tee bench-results/bench-$(shell date +%Y%m%d-%H%M%S).txt

bench-run: setup-go-work ## Runs benchmarks without comparison.
	@echo "Running benchmarks for $(BENCH_PKG)"
	cd $(ROOT) && $(GO) test -bench=. -benchmem -benchtime=$(BENCH_TIME) -count=$(BENCH_COUNT) -v $(BENCH_PKG)

bench-compare: benchstat-install ## Compares two benchmark result files.
	@echo "Usage: make bench-compare BASE=old.txt HEAD=new.txt"
	@if [ -z "$(BASE)" ] || [ -z "$(HEAD)" ]; then \
		echo "Error: BASE and HEAD must be specified"; \
		echo "Example: make bench-compare BASE=bench-results/old.txt HEAD=bench-results/new.txt"; \
		exit 1; \
	fi
	$(GOBIN)/benchstat -delta-test=none -geomean $(BASE) $(HEAD)

bench-compare-delta: benchstat-install ## Compares benchmarks with statistical significance test.
	@echo "Usage: make bench-compare-delta BASE=old.txt HEAD=new.txt [ALPHA=0.05]"
	@if [ -z "$(BASE)" ] || [ -z "$(HEAD)" ]; then \
		echo "Error: BASE and HEAD must be specified"; \
		exit 1; \
	fi
	ALPHA=${ALPHA:-0.05}; \
	$(GOBIN)/benchstat -delta-test=utest -alpha=$$ALPHA -geomean $(BASE) $(HEAD)

bench-save-baseline: setup-go-work benchstat-install ## Saves current benchmarks as baseline for future comparison.
	@echo "Saving benchmark baseline"
	@mkdir -p bench-results
	cd $(ROOT) && $(GO) test -bench=. -benchmem -benchtime=$(BENCH_TIME) -count=$(BENCH_COUNT) -v $(BENCH_PKG) > bench-results/baseline.txt
	@echo "Baseline saved to bench-results/baseline.txt"

bench-check-regression: benchstat-install ## Checks for performance regression against baseline.
	@echo "Checking for performance regression"
	@if [ ! -f "bench-results/baseline.txt" ]; then \
		echo "Error: No baseline found. Run 'make bench-save-baseline' first."; \
		exit 1; \
	fi
	@mkdir -p bench-results
	cd $(ROOT) && $(GO) test -bench=. -benchmem -benchtime=$(BENCH_TIME) -count=$(BENCH_COUNT) -v $(BENCH_PKG) > bench-results/current.txt
	@echo "=== Comparison Results ==="
	$(GOBIN)/benchstat -delta-test=utest -alpha=0.05 -geomean bench-results/baseline.txt bench-results/current.txt

bench-message: setup-go-work ## Runs benchmarks specifically for message-related tests.
	@echo "Running message benchmarks"
	cd $(ROOT) && $(GO) test -bench="Benchmark(WebSocket|Post)" -benchmem -benchtime=$(BENCH_TIME) -count=$(BENCH_COUNT) -v ./public/model/...

bench-fuzz-example: setup-go-work ## Runs the example regression benchmarks (for testing CI gate).
	@echo "Running example regression benchmarks"
	cd $(ROOT) && $(GO) test -tags=fuzz_regression -bench="BenchmarkVulnerableExample" -benchmem -benchtime=$(BENCH_TIME) -count=$(BENCH_COUNT) -v ./public/model/...

.PHONY: docker-multiarch docker-multiarch-build docker-multiarch-push docker-multiarch-local

DOCKER_REGISTRY ?= mattermost
DOCKER_IMAGE ?= mattermost-server
DOCKER_TAG ?= dev
DOCKER_PLATFORMS ?= linux/amd64,linux/arm64

docker-multiarch: setup-go-work docker-multiarch-build ## Builds multi-architecture Docker image locally.
	@echo "Multi-arch Docker build complete"

docker-multiarch-build: ## Builds multi-architecture Docker image using buildx (outputs to registry or OCI tar).
	@echo "Building multi-arch Docker image for $(DOCKER_PLATFORMS)"
	@echo "Note: --load is not supported for multi-platform builds."
	@echo "      Use docker-multiarch-push to push to registry, or docker-multiarch-local for single-platform local build."
	@if ! docker buildx inspect mattermost-builder >/dev/null 2>&1; then \
		echo "Creating buildx builder instance..."; \
		docker buildx create --name mattermost-builder --use; \
		docker buildx inspect --bootstrap; \
	fi
	cd $(ROOT) && docker buildx build \
		--platform $(DOCKER_PLATFORMS) \
		--file build/Dockerfile.multiarch \
		--tag $(DOCKER_REGISTRY)/$(DOCKER_IMAGE):$(DOCKER_TAG) \
		.

docker-multiarch-push: ## Builds and pushes multi-architecture Docker image.
	@echo "Building and pushing multi-arch Docker image for $(DOCKER_PLATFORMS)"
	@if ! docker buildx inspect mattermost-builder >/dev/null 2>&1; then \
		echo "Creating buildx builder instance..."; \
		docker buildx create --name mattermost-builder --use; \
		docker buildx inspect --bootstrap; \
	fi
	cd $(ROOT) && docker buildx build \
		--platform $(DOCKER_PLATFORMS) \
		--file build/Dockerfile.multiarch \
		--tag $(DOCKER_REGISTRY)/$(DOCKER_IMAGE):$(DOCKER_TAG) \
		--push \
		.

docker-multiarch-local: ## Builds multi-architecture Docker image for local platform only.
	@echo "Building Docker image for local platform"
	cd $(ROOT) && docker build \
		--file build/Dockerfile.multiarch \
		--tag $(DOCKER_REGISTRY)/$(DOCKER_IMAGE):$(DOCKER_TAG) \
		.

docker-bake: ## Builds using docker bake configuration.
	@echo "Building with docker bake"
	cd $(ROOT)/build && docker buildx bake \
		--file docker-bake.hcl \
		--set "*.platform=$(DOCKER_PLATFORMS)" \
		mattermost

docker-bake-push: ## Builds and pushes using docker bake configuration.
	@echo "Building and pushing with docker bake"
	cd $(ROOT)/build && docker buildx bake \
		--file docker-bake.hcl \
		--set "*.platform=$(DOCKER_PLATFORMS)" \
		--push \
		mattermost

.PHONY: sentry-test sentry-init-example bench-message-e2e bench-latency

sentry-init-example: ## Shows example of Sentry initialization via environment variables.
	@echo "Sentry Environment Variables:"
	@echo ""
	@echo "  MM_SENTRY_DSN              - Sentry DSN (required)"
	@echo "  MM_SENTRY_ENVIRONMENT      - Environment (default: production)"
	@echo "  MM_SENTRY_RELEASE          - Release version (default: build hash)"
	@echo "  MM_SENTRY_DEBUG            - Enable debug mode (true/false)"
	@echo "  MM_SENTRY_SAMPLE_RATE      - Error sample rate (0.0-1.0, default: 1.0)"
	@echo "  MM_SENTRY_TRACES_RATE      - Traces sample rate (0.0-1.0, default: 0.0)"
	@echo "  MM_SENTRY_TAG_<KEY>        - Custom tags (e.g., MM_SENTRY_TAG_REGION=us-east-1)"
	@echo ""
	@echo "Example:"
	@echo "  export MM_SENTRY_DSN=https://your-dsn@sentry.io/123456"
	@echo "  export MM_SENTRY_ENVIRONMENT=staging"
	@echo "  export MM_SENTRY_TAG_SERVICE=mattermost-api"
	@echo "  make run-server"

sentry-test: setup-go-work ## Tests Sentry integration by sending a test error.
	@echo "Testing Sentry integration"
	@echo "Make sure MM_SENTRY_DSN is set"
	cd $(ROOT) && $(GO) run -tags '$(BUILD_TAGS)' ./scripts/sentry-test/main.go

bench-message-e2e: setup-go-work ## Runs end-to-end message latency benchmarks (requires test database).
	@echo "Running end-to-end message latency benchmarks"
	@echo "Note: These tests require a test database setup"
	cd $(ROOT) && $(GO) test -tags=bench_e2e -bench="BenchmarkMessageSendLatency" -benchmem -benchtime=$(BENCH_TIME) -count=$(BENCH_COUNT) -v ./channels/app/...

bench-latency: setup-go-work ## Runs all message latency benchmarks (unit + e2e).
	@echo "Running all message latency benchmarks"
	@echo "=== Unit-level benchmarks ==="
	cd $(ROOT) && $(GO) test -bench="Benchmark(WebSocket|Post)" -benchmem -benchtime=$(BENCH_TIME) -count=$(BENCH_COUNT) -v ./public/model/...
	@echo ""
	@echo "=== End-to-end benchmarks (requires test database) ==="
	cd $(ROOT) && $(GO) test -tags=bench_e2e -bench="BenchmarkMessageSendLatency" -benchmem -benchtime=$(BENCH_TIME) -count=$(BENCH_COUNT) -v ./channels/app/...
