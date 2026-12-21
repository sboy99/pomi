VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

PKG := github.com/sboy99/pomi/internal/version
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE ?= $(shell date -u +%Y-%m-%d)
LDFLAGS := -X $(PKG).Version=$(VERSION) -X $(PKG).Commit=$(COMMIT) -X $(PKG).Date=$(DATE)

.PHONY: build test lint fmt check snapshot clean

build:
	go build -ldflags "$(LDFLAGS)" -o bin/pomi ./cmd/pomi

test:
	go test -race ./...

lint:
	golangci-lint run

fmt:
	gofmt -w .

check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi
	go vet ./...
	$(MAKE) lint
	$(MAKE) test

snapshot:
	goreleaser release --snapshot --clean --skip=publish

clean:
	rm -rf bin
