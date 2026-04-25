GO ?= $(shell command -v go 2>/dev/null || printf '%s' /opt/homebrew/bin/go)
GOCACHE ?= /tmp/rsx-gocache
GOENV = env -u GOROOT GOCACHE=$(GOCACHE)
BIN = ./bin/rsx

.PHONY: all build run test fmt tidy vet lint release-dry-run clean

all: test build

build:
	mkdir -p ./bin
	$(GOENV) $(GO) build -o $(BIN) ./cmd/rsx

run:
	$(GOENV) $(GO) run ./cmd/rsx

test:
	mkdir -p $(GOCACHE)
	$(GOENV) $(GO) test ./...

fmt:
	find . -name '*.go' -print0 | xargs -0 $(GO)fmt -w

tidy:
	mkdir -p $(GOCACHE)
	$(GOENV) $(GO) mod tidy

vet:
	mkdir -p $(GOCACHE)
	$(GOENV) $(GO) vet ./...

lint:
	golangci-lint run

release-dry-run:
	mkdir -p $(GOCACHE)
	$(GOENV) goreleaser release --snapshot --clean

clean:
	rm -rf ./bin ./dist
