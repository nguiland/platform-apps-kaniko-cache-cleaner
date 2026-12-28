GO ?= go
BINARY := kaniko-cache-cleaner
BIN_DIR := bin
COVERAGE_DIR := coverage
COVERAGE_FILE := $(COVERAGE_DIR)/coverage.out
CMD_PACKAGE := ./cmd
PACKAGES ?=
COVERAGE_PACKAGES = $(if $(PACKAGES),$(PACKAGES),./...)

.PHONY: all build run coverage coverage-html coverage-func test vet fmt fmt-check check clean

all: check build

build:
	mkdir -p $(BIN_DIR)
	$(GO) build -trimpath -o $(BIN_DIR)/$(BINARY) $(CMD_PACKAGE)

run:
	$(GO) run $(CMD_PACKAGE)

coverage:
	mkdir -p $(COVERAGE_DIR)
	$(GO) test -coverprofile=$(COVERAGE_FILE) $(COVERAGE_PACKAGES)

coverage-html: coverage
	$(GO) tool cover -html=$(COVERAGE_FILE)

coverage-func: coverage
	$(GO) tool cover -func=$(COVERAGE_FILE)

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w .

fmt-check:
	@set -e; \
	unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then \
		printf 'Go files need formatting. Run make fmt:\n%s\n' "$$unformatted" >&2; \
		exit 1; \
	fi

check: fmt-check vet test

clean:
	rm -rf $(BIN_DIR)
	rm -rf $(COVERAGE_DIR)
