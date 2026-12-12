FROM node:22-alpine AS frontend
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.27.3-alpine3.24 AS go-build
WORKDIR /src
ENV CGO_ENABLED=0

FROM go-build AS go-module
COPY go.mod go.sum ./

FROM go-module AS backend
COPY cmd/rest/ ./cmd/rest/
COPY internal/ ./internal/
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/rest ./cmd/rest

FROM go-module AS snapshot-build
COPY cmd/snapshot/ ./cmd/snapshot/
COPY cmd/snapshot-cleanup/ ./cmd/snapshot-cleanup/
COPY internal/ ./internal/
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/snapshot ./cmd/snapshot-cleanup

FROM go-build AS supercronic-build
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOTOOLCHAIN=local go install -trimpath -ldflags="-s -w" github.com/aptible/supercronic@v0.2.51

FROM go-module AS goose
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -tags "no_clickhouse no_libsql no_mssql no_sqlite3 no_vertica no_ydb" \
    -o /out/goose github.com/pressly/goose/v3/cmd/goose

FROM alpine:3.24 AS runtime
WORKDIR /app
USER 65532:65532

FROM runtime AS migrate
COPY --from=goose /out/goose /app/goose
COPY migrations/psql/ /app/migrations/
ENTRYPOINT ["/app/goose", "-dir", "/app/migrations"]
CMD ["up"]

FROM runtime AS snapshots
USER root
RUN apk add --no-cache tzdata \
    && mkdir -m 750 /app/snapshots \
    && chown 65532:65532 /app/snapshots
COPY --from=snapshot-build /out/snapshot /out/snapshot-cleanup /app/
COPY --from=supercronic-build /go/bin/supercronic /app/supercronic
COPY docker/cron/snapshot/full.crontab /app/snapshot.crontab
USER 65532:65532
ENTRYPOINT ["/app/supercronic", "-json", "-passthrough-logs", "/app/snapshot.crontab"]

FROM runtime AS app
COPY --from=backend /out/rest /app/rest
COPY --from=frontend /src/web/dist /app/web/dist
EXPOSE 8080
ENTRYPOINT ["/app/rest"]
