# PMT Technical

This repo is for the PMT technical test. Q1 is a small Go API built with Gin.

## Questions

- [Q1: Subscriber Usage API](docs/q1.md)

## Run locally

Use the Go version in `go.mod` and start the server from the project root.

```sh
GO_ENV=dev make run
```

The server runs on `http://localhost:8080`. For live reload, run `GO_ENV=dev make dev`. If you use a local `.env` file, `.env.example` shows the setting to add.

## Checks

```sh
make test
make test-verbose
make lint
```
