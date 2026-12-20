VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: build test lint fmt check clean

build:
	go build -ldflags "-X main.version=$(VERSION)" -o bin/pomi ./cmd/pomi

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

clean:
	rm -rf bin
