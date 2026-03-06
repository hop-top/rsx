GO ?= /opt/homebrew/bin/go
GOCACHE ?= /tmp/rsx-gocache
GOENV = env -u GOROOT GOCACHE=$(GOCACHE)
BIN = ./bin/rsx

.PHONY: all build run test fmt tidy clean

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

clean:
	rm -rf ./bin
