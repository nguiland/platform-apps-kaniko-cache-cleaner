GO ?= go
BINARY := kaniko-cache-cleaner
BIN_DIR := bin

.PHONY: all build run test vet fmt fmt-check check clean

all: check build

build:
	mkdir -p $(BIN_DIR)
	$(GO) build -trimpath -o $(BIN_DIR)/$(BINARY) .

run:
	$(GO) run .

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
	rm -f $(BIN_DIR)/$(BINARY)
