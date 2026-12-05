GO ?= go
GOLANGCI_LINT ?= golangci-lint
BUF ?= buf
DOCKER ?= docker
TEST_DATABASE_URL ?= postgres://pr6:pr6@127.0.0.1:55432/pr6?sslmode=disable

.PHONY: check build run test test-unit test-api test-contract test-system test-race db-up db-down migrate fmt lint lint-fix proto proto-lint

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

test-system:
	TEST_DATABASE_URL="$(TEST_DATABASE_URL)" $(GO) test -tags=system -count=1 ./tests/system

test-race:
	$(GO) test -race -count=1 ./...

db-up:
	$(DOCKER) compose up -d --wait postgres

db-down:
	$(DOCKER) compose down

migrate:
	$(DOCKER) compose exec -T postgres psql -U pr6 -d pr6 -v ON_ERROR_STOP=1 --single-transaction -f - < migrations/001_create_evaluation_history.sql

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
