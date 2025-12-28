# spell-checker:disable

# Configuration
PACKAGES := ./goset/... ./golangset/... ./k8ssets/...
BENCH_FLAGS := -bench=. -run=^$$ -benchmem -count=10
OUTPUT_DIR := bench_results

# Targets
.PHONY: all clean bench compare install-tools

all: install-tools bench compare

# 1. Install benchstat if not present
install-tools:
	@command -v benchstat >/dev/null 2>&1 || { \
		echo "Installing benchstat..."; \
		go install golang.org/x/perf/cmd/benchstat@latest; \
	}

# 2. Run benchmarks for each package and save results
bench:
	@mkdir -p $(OUTPUT_DIR)
	@echo "Running GoSet benchmarks..."
	go test ./goset/... $(BENCH_FLAGS) | tee $(OUTPUT_DIR)/goset.txt
	@echo "Running GolangSet benchmarks..."
	go test ./golangset/... $(BENCH_FLAGS) | tee $(OUTPUT_DIR)/golangset.txt
	@echo "Running K8sSets benchmarks..."
	go test ./k8ssets/... $(BENCH_FLAGS) | tee $(OUTPUT_DIR)/k8ssets.txt

# 3. Compare all three using benchstat
# benchstat will use the first file as the baseline
compare:
	@benchstat -col ".file" -ignore pkg $(OUTPUT_DIR)/golangset.txt $(OUTPUT_DIR)/goset.txt > $(OUTPUT_DIR)/golangset_stat.txt
	@benchstat -col ".file" -ignore pkg $(OUTPUT_DIR)/k8ssets.txt $(OUTPUT_DIR)/goset.txt > $(OUTPUT_DIR)/k8sset_stat.txt
clean:
	rm -rf $(OUTPUT_DIR)