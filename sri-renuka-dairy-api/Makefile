ROOT := $(dir $(abspath $(lastword $(MAKEFILE_LIST))))
GO ?= $(shell if [ -x "$(ROOT)../.tools/go/bin/go" ]; then echo "$(ROOT)../.tools/go/bin/go"; elif [ -x "$(ROOT).tools/go/bin/go" ]; then echo "$(ROOT).tools/go/bin/go"; else echo go; fi)
GOFMT ?= $(shell if [ -x "$(ROOT)../.tools/go/bin/gofmt" ]; then echo "$(ROOT)../.tools/go/bin/gofmt"; elif [ -x "$(ROOT).tools/go/bin/gofmt" ]; then echo "$(ROOT).tools/go/bin/gofmt"; else echo gofmt; fi)
BIN_DIR := $(ROOT)bin
MIGRATE := $(GO) run ./cmd/migrate

ifneq (,$(wildcard .env))
include .env
export
endif

.PHONY: setup run dev build clean fmt lint vet security test test-unit test-integration test-e2e test-race coverage db-up db-down migrate-up migrate-down migrate-create seed seed-demo purge-demo-data backup archive-snapshot archive-restore sqlc docker-build docker-up docker-up-build docker-down docker-migrate docker-seed verify deploy

setup:
	$(GO) mod download
	mkdir -p tmp/jwt tmp/backups
	@if [ ! -f tmp/jwt/private.pem ]; then openssl genrsa -out tmp/jwt/private.pem 2048 && openssl rsa -in tmp/jwt/private.pem -pubout -out tmp/jwt/public.pem; fi
	@if [ ! -f .env ]; then cp .env.example .env; fi
	./scripts/setup.sh

run:
	$(GO) run ./cmd/api

dev: run

build:
	mkdir -p $(BIN_DIR)
	$(GO) build -o $(BIN_DIR)/api ./cmd/api
	$(GO) build -o $(BIN_DIR)/migrate ./cmd/migrate
	$(GO) build -o $(BIN_DIR)/worker ./cmd/worker

clean:
	rm -rf $(BIN_DIR) coverage.out

fmt:
	$(GOFMT) -w $$(find . -name '*.go' -not -path './tmp/*')

lint:
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run; else echo "golangci-lint is not installed"; exit 1; fi

vet:
	$(GO) vet ./...

security:
	@if command -v govulncheck >/dev/null 2>&1; then govulncheck ./...; else echo "govulncheck is not installed"; exit 1; fi

test:
	$(GO) test ./...

test-unit:
	$(GO) test ./internal/... ./cmd/...

test-integration:
	$(GO) test ./tests/integration/...

test-e2e:
	$(GO) test ./tests/e2e/...

test-race:
	$(GO) test -race ./...

coverage:
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out

db-up:
	@if [ -x "$(ROOT)../scripts/dev/start-local-postgres.sh" ]; then "$(ROOT)../scripts/dev/start-local-postgres.sh"; fi
	PGHOST=127.0.0.1 PGPORT=5433 PGUSER=dfms psql -d postgres -tc "SELECT 1 FROM pg_database WHERE datname = 'dairy_management'" | grep -q 1 || PGHOST=127.0.0.1 PGPORT=5433 PGUSER=dfms psql -d postgres -c "CREATE DATABASE dairy_management"

db-down:
	@echo "Local PostgreSQL is left running to avoid accidental data loss. Stop it manually if required."

migrate-up:
	$(MIGRATE) up

migrate-down:
	$(MIGRATE) down

migrate-create:
	@test -n "$(NAME)" || (echo "NAME is required, example: make migrate-create NAME=create_animals" && exit 1)
	@version=$$(ls database/migrations/*.up.sql 2>/dev/null | wc -l | tr -d ' '); \
	next=$$(printf "%06d" $$((version + 1))); \
	touch database/migrations/$${next}_$(NAME).up.sql database/migrations/$${next}_$(NAME).down.sql; \
	echo "created database/migrations/$${next}_$(NAME).up.sql"

seed:
	./scripts/seed.sh

seed-demo:
	SEED_DEMO=1 SEED_BULK=1 ./scripts/seed.sh

purge-demo-data:
	./scripts/purge_demo_data.sh

backup:
	./scripts/backup.sh

archive-snapshot:
	@chmod +x scripts/archive-snapshot.sh
	./scripts/archive-snapshot.sh

archive-restore:
	@chmod +x scripts/archive-restore.sh
	ARCHIVE="$(ARCHIVE)" CONFIRM_RESTORE="$(CONFIRM_RESTORE)" ./scripts/archive-restore.sh

seed-bulk:
	./scripts/seed_bulk.sh

sqlc:
	@if command -v sqlc >/dev/null 2>&1; then sqlc generate; else echo "sqlc is not installed"; exit 1; fi

docker-build:
	docker build -f deployments/docker/Dockerfile -t renuka-dairy-api:latest .

docker-up:
	docker compose up -d

docker-up-build:
	docker compose up -d --build

docker-down:
	docker compose down

docker-migrate:
	docker compose exec api /app/migrate up

docker-seed:
	docker compose --profile seed run --rm seed

verify: fmt vet test

deploy:
	./scripts/deploy.sh
