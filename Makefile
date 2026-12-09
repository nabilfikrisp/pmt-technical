.PHONY: run dev test test-verbose lint fmt

run:
	go run ./cmd/rest

dev:
	go tool air -c .air.toml

test:
	go test ./...

test-verbose:
	GIN_MODE=test go test -v ./...

lint:
	go tool -modfile=golangci-lint.mod golangci-lint run

fmt:
	go tool -modfile=golangci-lint.mod golangci-lint fmt
