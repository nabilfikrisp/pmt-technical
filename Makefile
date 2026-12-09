.PHONY: run dev lint fmt

run:
	go run ./cmd/rest

dev:
	go tool air -c .air.toml

lint:
	go tool -modfile=golangci-lint.mod golangci-lint run

fmt:
	go tool -modfile=golangci-lint.mod golangci-lint fmt
