BINARY          := code-sandbox
DEFAULT_VERSION := v0.1.0
include ../code-common/build-utils/version.mk

BACKEND_SRCS    := $(shell find . -type f \( -name "*.go" -o -name "go.mod" -o -name "go.sum" \) -not -path "./data/*" -not -path "./.git/*")
CORPUS_SRCS     := $(shell find corpus -type f 2>/dev/null)
BENCH_SRCS      := $(shell find benchmarks -type f 2>/dev/null)

.PHONY: all build release test lint lint-corpus clean clean-bin run test-db-gc

all: build

build: $(BINARY)

$(BINARY): $(BACKEND_SRCS) $(CORPUS_SRCS) $(BENCH_SRCS)
	@echo "Building $(BINARY) ($(VERSION))..."
	go build -ldflags "$(VERSION_LDFLAGS)" -o $(BINARY) ./cmd/code-sandbox

release:
	@if [ -n "$(GIT_DIRTY)" ]; then \
		echo "ERROR: Git working tree is dirty ($(COMMIT)); commit or stash changes before release build." >&2; \
		git status --short >&2; \
		exit 1; \
	fi
	@$(MAKE) build

run: build
	./$(BINARY) serve

lint-corpus:
	@echo "Checking C++ corpus syntax..."
	@if command -v g++ >/dev/null 2>&1; then \
		for f in $$(find corpus/demo-cpp-motion-ctrl -name "*.cpp" | sort); do \
			g++ -std=c++17 -fsyntax-only -Wall -Wextra -Icorpus/demo-cpp-motion-ctrl -Icorpus/demo-cpp-motion-ctrl/include "$$f" || exit 1; \
		done; \
		echo "C++ corpus syntax OK"; \
	else \
		echo "WARN: g++ not found, skipping C++ syntax check"; \
	fi
	@echo "Checking Python corpus syntax..."
	@if command -v python3 >/dev/null 2>&1; then \
		PYTHONDONTWRITEBYTECODE=1 python3 -m py_compile $$(find corpus/demo-py-risk-api -name "*.py" | sort) || exit 1; \
		find corpus/demo-py-risk-api -name "__pycache__" -type d -exec rm -rf {} + 2>/dev/null || true; \
		echo "Python corpus syntax OK"; \
	else \
		echo "WARN: python3 not found, skipping Python syntax check"; \
	fi
	@echo "Checking Go corpus vet..."
	@for dir in $$(find corpus -maxdepth 1 -type d -name "demo-trade-*" | sort); do \
		tmp_go=$$(mktemp -d); \
		cp -r "$$dir/." "$$tmp_go/" && \
		mv "$$tmp_go/go.mod.tmpl" "$$tmp_go/go.mod" && \
		(cd "$$tmp_go" && go vet ./...) ; \
		status=$$?; \
		rm -rf "$$tmp_go"; \
		if [ $$status -ne 0 ]; then \
			echo "Go vet failed on $$dir"; \
			exit $$status; \
		fi; \
	done
	@echo "Go corpus vet OK"

GO_PKGS := ./cmd/... ./config/... ./corpus ./pkg/...

lint: lint-corpus
	@echo "Checking Go formatting and vet..."
	@unformatted=$$(gofmt -l . | grep -v '^corpus/' | grep -v '^data/' || true); \
	if [ -n "$$unformatted" ]; then \
		echo "gofmt check failed on:"; echo "$$unformatted"; exit 1; \
	fi
	@go vet $(GO_PKGS)

test: lint
	@echo "Running code-sandbox tests..."
	go test -v -count=1 $(GO_PKGS)

clean:
	rm -rf $(BINARY) data/

clean-bin:
	rm -f $(BINARY)

test-db-gc:
	@bash ../code-common/scripts/test-db-gc.sh
