.PHONY: up down run dev build-web db-up db-down migrate test test-verbose test-postgres lint fmt

compose := docker compose -f docker/compose.yaml
test_db_compose := docker compose -f docker/compose.test.yml -p pmt-technical-test-$$$$
go_packages := ./cmd/... ./internal/...

run:
	go run ./cmd/rest

up:
ifeq ($(RESET_DB),1)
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

dev:
	go tool air -c .air.toml

build-web:
	npm --prefix web ci
	npm --prefix web run build

db-up:
	$(compose) up -d --wait db

db-down:
	$(compose) down db

migrate:
	@if [ -n "$$DATABASE_URL" ]; then export GOOSE_DBSTRING="$$DATABASE_URL"; fi; \
	GOOSE_DRIVER=postgres go tool goose -dir migrations/psql up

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
