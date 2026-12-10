.PHONY: run dev db-up db-down migrate test test-verbose test-postgres lint fmt

db_compose := docker compose --project-directory . -f docker/compose.yaml
test_db_compose := docker compose -f docker/compose.test.yml -p pmt-technical-test-$$$$

run:
	go run ./cmd/rest

dev:
	go tool air -c .air.toml

db-up:
	$(db_compose) up -d --wait db

db-down:
	$(db_compose) down

migrate:
	@if [ -n "$$DATABASE_URL" ]; then export GOOSE_DBSTRING="$$DATABASE_URL"; fi; \
	GOOSE_DRIVER=postgres go tool goose -dir migrations/psql up

test:
	go test ./...

test-verbose:
	GIN_MODE=test go test -v ./...

test-postgres:
	@set -eu; \
	trap '$(test_db_compose) down || exit 1' EXIT; \
	trap 'exit 130' INT; trap 'exit 143' TERM; \
	$(test_db_compose) up -d --wait db; \
	address=$$($(test_db_compose) port db 5432); \
	GIN_MODE=test TEST_DATABASE_URL="postgres://pmt_test:pmt_test@$$address/pmt_test?sslmode=disable" \
		go test -race -count=1 -v ./...

lint:
	go tool -modfile=golangci-lint.mod golangci-lint run

fmt:
	go tool -modfile=golangci-lint.mod golangci-lint fmt
