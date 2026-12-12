.DEFAULT_GOAL := run

compose := docker compose -f docker/compose.yaml

ifeq ($(origin PORT),command line)
export APP_PORT := $(PORT)
endif

# Docker stack
.PHONY: up down app\:up

up:
ifeq ($(PRUNE),1)
	$(compose) build
	$(compose) down --volumes
	$(compose) up --no-build --wait
else ifeq ($(RESET_DB),1)
	$(compose) build
	@set -eu; \
	settings=$$($(compose) config --environment); \
	project=$$(printf '%s\n' "$$settings" | sed -n 's/^COMPOSE_PROJECT_NAME=//p'); \
	test -n "$$project"; \
	volume=$$(docker volume ls -q \
		--filter "label=com.docker.compose.project=$$project" \
		--filter "label=com.docker.compose.volume=postgres-data"); \
	$(compose) down; \
	if [ -n "$$volume" ]; then docker volume rm "$$volume"; fi
	$(compose) up --no-build --wait
else
	$(compose) up --build --wait
endif

down:
	$(compose) down

app\:up:
	$(compose) up --build --wait app

# Database
.PHONY: db\:up db\:down db\:psql migrate

db\:up:
	$(compose) up -d --wait db

db\:down:
	$(compose) down db

db\:psql:
	$(compose) exec db sh -c 'exec psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

migrate:
	@if [ -n "$$DATABASE_URL" ]; then export GOOSE_DBSTRING="$$DATABASE_URL"; fi; \
	GOOSE_DRIVER=postgres go tool goose -dir migrations/psql up

# Usage snapshots
.PHONY: snapshot\:up snapshot\:stop snapshot\:run-once snapshot\:csv\:export
.PHONY: snapshot\:cleanup\:run-once snapshot\:crontab\:check
SLOT ?= full

snapshot\:up:
	$(compose) up -d --build snapshots

snapshot\:stop:
	$(compose) stop snapshots

snapshot\:crontab\:check:
	$(compose) exec -T snapshots /app/supercronic -test /app/snapshot.crontab

snapshot\:run-once:
	$(compose) exec -T snapshots /app/snapshot -slot "$(SLOT)"

snapshot\:cleanup\:run-once:
	$(compose) exec -T snapshots /app/snapshot-cleanup

snapshot\:csv\:export:
	mkdir -p csv-snapshots
	$(compose) cp snapshots:/app/snapshots/. ./csv-snapshots

# Docker logs
.PHONY: snapshot\:log log\:copy app\:log\:copy db\:log\:copy migrate\:log\:copy snapshot\:log\:copy

define copy_logs
@set -eu; \
mkdir -p logs; \
tmp=$$(mktemp "logs/$(1).XXXXXX"); \
trap 'rm -f "$$tmp"' EXIT; \
$(compose) logs --no-color $(2) > "$$tmp" 2>&1 || { cat "$$tmp" >&2; exit 1; }; \
mv "$$tmp" "logs/$(1)"
endef

snapshot\:log:
	$(compose) logs snapshots

log\:copy:
	$(call copy_logs,compose.log)

app\:log\:copy:
	$(call copy_logs,app.log,--no-log-prefix app)

db\:log\:copy:
	$(call copy_logs,db.log,--no-log-prefix db)

migrate\:log\:copy:
	$(call copy_logs,migrate.log,--no-log-prefix migrate)

snapshot\:log\:copy:
	$(call copy_logs,snapshots.log,--no-log-prefix snapshots)

# Local development
.PHONY: run dev build-web

run:
	go run ./cmd/rest

dev:
	go tool air -c .air.toml

build-web:
	npm --prefix web ci
	npm --prefix web run build

# Tests and code checks
.PHONY: test test-verbose test-postgres lint fmt

test_db_compose := docker compose -f docker/compose.test.yml -p pmt-technical-test-$$$$
go_packages := ./cmd/... ./internal/...

test:
	go test $(go_packages)

test-verbose:
	GIN_MODE=test go test -v $(go_packages)

test-postgres:
	@set -eu; \
	trap '$(test_db_compose) down || exit 1' EXIT; \
	trap 'exit 130' INT; trap 'exit 143' TERM; \
	$(test_db_compose) up -d --wait db; \
	address=$$($(test_db_compose) port db 5432); \
	GIN_MODE=test TEST_DATABASE_URL="postgres://pmt_test:pmt_test@$$address/pmt_test?sslmode=disable" \
		go test -race -count=1 -v $(go_packages)

lint:
	go tool -modfile=golangci-lint.mod golangci-lint run $(go_packages)

fmt:
	go tool -modfile=golangci-lint.mod golangci-lint fmt $(go_packages)
