GO ?= go
GOLANGCI_LINT ?= golangci-lint
BUF ?= buf

.PHONY: check build run test test-unit test-api test-contract test-race fmt lint lint-fix proto proto-lint

check: lint proto-lint test

build:
	$(GO) build ./...

run:
	$(GO) run ./cmd/credit-api

test:
	$(GO) test -count=1 ./...

test-unit:
	$(GO) test -count=1 ./internal/service/creditdecision

test-api:
	$(GO) test -count=1 ./internal/api/creditevaluation

test-contract:
	$(GO) test -count=1 ./internal/client/creditscore

test-race:
	$(GO) test -race -count=1 ./...

fmt:
	$(GOLANGCI_LINT) fmt ./...

lint:
	$(GOLANGCI_LINT) run ./...

lint-fix:
	$(GOLANGCI_LINT) run --fix ./...

proto:
	$(BUF) generate

proto-lint:
	$(BUF) lint
