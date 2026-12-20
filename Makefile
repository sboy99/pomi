VERSION ?= dev
BIN := bin/pomi
GOLANGCI_LINT := github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest

.PHONY: build test lint fmt

build:
	go build -ldflags "-X main.version=$(VERSION)" -o $(BIN) ./cmd/pomi

test:
	go test -race ./...

lint:
	go run $(GOLANGCI_LINT) run

fmt:
	gofmt -w .
