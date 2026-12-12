# PMT Technical

Record subscriber usage through the Go API or the optional web app. PostgreSQL stores the records, and the scheduler exports them as CSV snapshots.

Run Q1 and Q2 from this README. The linked guides cover the API contract, scheduling, and retention in detail.

| Exercise                    | Where to review it                                                                                   |
| --------------------------- | ---------------------------------------------------------------------------------------------------- |
| Q1 Subscriber usage API     | [Run the API](#q1-run-the-subscriber-usage-api) · [API reference](docs/q1.md)                        |
| Q2 Snapshot automation      | [Run exports and cleanup](#q2-run-snapshot-exports-and-cleanup) · [Automation reference](docs/q2.md) |
| Q3 Subscriber and usage SQL | [Run all five queries and compare results](docs/q3.md)                                               |
| Q4 Troubleshooting          | [Reducer fix, explanation, and passing checks](docs/q4.md)                                           |

## Start the app

Start Docker, then run this from the repository root with Docker Compose and Make installed. The Docker setup uses defaults from Compose, so you can start it without creating an `.env` file.

```sh
make up
```

Open the [Usage page](http://localhost:8080/usages) or check the [API health endpoint](http://localhost:8080/api/health) for `{"status":"ok"}`. The command starts the web app, API, database, and snapshot scheduler. A fresh database includes six subscribers and eight usage records.

To match Q3’s expected results, run the SQL examples before recording new usage. [Q3 verification steps](docs/q3.md#try-all-five-answers)

If port 8080 is in use, run `make up PORT=3000` and substitute that port in the app and API examples. If PostgreSQL's host port 5432 is in use, run `POSTGRES_PORT=5433 make up` with an available port.

## Q1. Run the subscriber usage API

After `make up`, use `POST /api/usages` to record usage for `SUB03` and `GET /api/usages` to retrieve it.

```sh
curl -fsS -w '\n' http://localhost:8080/api/usages \
  -H 'Content-Type: application/json' \
  -d '{"subscriberId":"SUB03","callMinutes":5,"smsCount":2,"dataUsageMB":100}'
curl -fsS -w '\n' 'http://localhost:8080/api/usages?subscriberId=SUB03'
```

The POST returns `201` with the saved record and its UTC `timestamp`. The GET returns `200` with `items`, `page`, `limit`, and `total`. Check that `items` contains the new record.

You can also enter the same values in **Record usage** and filter **Usage records** by `SUB03` on the [Usage page](http://localhost:8080/usages).

## Q2. Run snapshot exports and cleanup

`make up` schedules full exports at **08:00, 12:00, and 15:00 Western Indonesia Time (WIB)** and cleanup at **16:00 WIB**.

To try both jobs immediately, export usage, copy the CSVs to your machine, and run cleanup.

```sh
make snapshot:run-once
make snapshot:csv:export
make snapshot:cleanup:run-once
```

Open the exported CSV in `csv-snapshots/` and look for `SUB03,5,2,100` if you ran Q1. Cleanup removes snapshots older than 30 days from the Docker volume and logs how many it deleted.

## Run services separately

| Command            | What it starts                               |
| ------------------ | -------------------------------------------- |
| `make app:up`      | Web app, API, and database dependencies      |
| `make snapshot:up` | Snapshot scheduler and database dependencies |
| `make db:up`       | PostgreSQL                                   |

Use `make db:down` to stop and remove the PostgreSQL container while keeping its data volume.

After `make up`, run `make db:psql` to open an interactive PostgreSQL shell with the sample data. Type `\q` to exit.

To follow API logs, run the following command.

```sh
docker compose -f docker/compose.yaml logs --tail=100 -f app
```

Run `make down` to stop the stack and keep both data volumes. Run `make up RESET_DB=1` to reset PostgreSQL and restore the seed data while keeping Docker snapshots.

Run `make up PRUNE=1` for a clean Docker start. It deletes the project's PostgreSQL volume, snapshot volume, and container logs, then starts the full stack and reloads the seed data. Downloaded CSVs and log files stay in the repo.

## Save logs to a file

These commands save the current Docker logs under `logs/`.

| Command                  | Output                                               |
| ------------------------ | ---------------------------------------------------- |
| `make log:copy`          | `logs/compose.log` with all services and their names |
| `make app:log:copy`      | `logs/app.log`                                       |
| `make db:log:copy`       | `logs/db.log`                                        |
| `make migrate:log:copy`  | `logs/migrate.log`                                   |
| `make snapshot:log:copy` | `logs/snapshots.log`                                 |

## Run locally

Install Go 1.27.3 or newer for the API. Building the frontend also requires Node.js 22.22 or newer and npm. To configure PostgreSQL, copy `.env.example` to `.env` if the file doesn’t exist, then adjust the settings to match your database. [Example settings](.env.example)

```sh
make db:up
make migrate
make build-web
make run
```

Open the [local app](http://localhost:8080/usages). The API is under `/api` on the same port. Skip `make build-web` for an API-only run.

Use `make dev` for Go live reload. For frontend live reload, run `npm --prefix web run dev` while Go is running and open the [frontend development server](http://localhost:5173).

Set `HTTP_PORT` in `.env` to change the Go listener port. Set `APP_PORT` to publish a different port on the host when running Docker.

## Run tests

- `make test` runs the Go tests. Set `TEST_DATABASE_URL` to include the PostgreSQL integration tests.
- `make test-postgres` starts a disposable PostgreSQL container and runs the full Go suite with the race detector.
