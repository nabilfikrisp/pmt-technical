# PMT Technical

## Questions

- [Q1: Subscriber Usage API](docs/q1.md)

## Run with Docker

```sh
make up
```

Open `http://localhost:8080`. Docker builds the frontend and Go server. Goose runs before the app starts and seeds a new database once. `make down` stops the stack and keeps the PostgreSQL volume.

Set `HTTP_PORT` in `.env` to change the Go listener port for both Docker and local development. Docker publishes that port by default. Set `APP_PORT` to publish a different host port.

Run `make up RESET_DB=1` to delete the Compose PostgreSQL volume and start again with the initial seed data. This removes all data added to that database.

The API writes access and panic logs as JSON Lines to stdout. Docker's `local` driver stores and rotates them per container. Docker drops new entries when its non-blocking buffer fills, and removing the container removes its log history.

```sh
docker compose -f docker/compose.yaml logs --tail=100 -f app
```

Docker checks `GET /api/health`. It returns `200 OK` when PostgreSQL responds to a ping and `503 Service Unavailable` otherwise. Health checks are excluded from the access log.

## Run locally

Add the PostgreSQL settings to your local `.env`. Building the frontend requires Node.js 22.22 or newer. [Example settings](.env.example)

```sh
make db-up
make migrate
make build-web
make run
```

Open `http://localhost:8080` for the frontend. The API is under `/api` on the same port. Skip `make build-web` for an API-only run.

Use `make dev` for Go live reload. For frontend live reload, run `npm --prefix web run dev` while Go is running and open `http://localhost:5173`.

## Run tests

- `make test` runs the use-case and server tests. The PostgreSQL-backed handler, repository, and statement timeout tests also run if you set `TEST_DATABASE_URL`.
- `make test-postgres` starts a disposable PostgreSQL container and sets `TEST_DATABASE_URL` for the full suite. It runs with the race detector and disables the test cache. Handler and repository tests use separate schemas so they can run concurrently.
