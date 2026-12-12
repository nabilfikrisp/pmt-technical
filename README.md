# PMT Technical

Record subscriber usage in the web app or through the API, then export the stored records as a CSV snapshot.

## Start the app

With Docker running and Docker Compose and Make installed, run this from the repo root.

```sh
make up
```

Open the [Usage page](http://localhost:8080/usages). A fresh database includes six subscribers and eight usage records. The same command starts the snapshot scheduler.

Use `make up PORT=<port>` to publish the app on any available host port. For example, run `make up PORT=3000` and open the [Usage page on port 3000](http://localhost:3000/usages). Use the same port in the other app and API URLs below.

## Record and check usage

1. In **Record usage**, enter `SUB03` for **Subscriber ID**, `5` for **Call minutes**, `2` for **SMS count**, and `100` for **Data usage (MB)**.
2. Click **Save usage**. Look for **Usage saved for SUB03.**
3. In **Usage records**, enter `SUB03` in **Filter by subscriber ID** and click **Apply filter**. Check for the new row with 5 minutes, 2 SMS, and 100 MB.

To check the same result directly, open the [usage API response for SUB03](http://localhost:8080/api/usages?subscriberId=SUB03). The [subscriber directory](http://localhost:8080/subscribers) shows the available subscribers.

## Generate and check a CSV

Run a full export and copy the snapshots to your machine.

```sh
make snapshot:run-once
make snapshot:csv:export
```

Open the file named in the `snapshot_saved` log entry inside the local `csv-snapshots/` folder. If you recorded the example above, look for `SUB03,5,2,100` at the start of a CSV row. By default, the scheduler exports all stored usage at 08:00, 12:00, and 15:00 Western Indonesia Time (WIB).

- [Q1 API endpoints and curl examples](docs/q1.md)
- [Q2 snapshot schedule, file format, and logs](docs/q2.md)
- [Q3 SQL answers and expected results](docs/q3.md)

## Run services separately

| Command            | What it starts                               |
| ------------------ | -------------------------------------------- |
| `make app:up`      | Web app, API, and database dependencies      |
| `make snapshot:up` | Snapshot scheduler and database dependencies |
| `make db:up`       | PostgreSQL                                   |

Use `make db:down` to stop and remove the PostgreSQL container while keeping its data volume.

After `make up`, run `make db:psql` to open an interactive PostgreSQL shell with the sample data. Type `\q` to exit.

To check the API and its database connection, open the [health endpoint](http://localhost:8080/api/health) and look for `{"status":"ok"}`. To follow API logs, run the following command.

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

Use Go for the API and Node.js 22.22 or newer to build the frontend. Add the PostgreSQL settings to your local `.env`. [Example settings](.env.example)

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
