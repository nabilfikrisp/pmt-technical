# PMT Technical

## Questions

- [Q1: Subscriber Usage API](docs/q1.md)

## Run locally

Add the PostgreSQL settings to your local `.env`. [Example settings](.env.example)

```sh
make db-up
make migrate
make run
```

The API runs at `http://localhost:8080`. Use `make dev` for live reload.

## Run tests

- `make test` runs the use-case and server tests. The PostgreSQL-backed handler, repository, and statement timeout tests also run if you set `TEST_DATABASE_URL`.
- `make test-postgres` starts a disposable PostgreSQL container and sets `TEST_DATABASE_URL` for the full suite. It runs with the race detector and disables the test cache. Handler and repository tests use separate schemas so they can run concurrently.
