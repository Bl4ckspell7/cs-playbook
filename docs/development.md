# Development

Needs Go (the version in `go.mod`), Docker and golangci-lint. Code generators (sqlc) run through `go tool`, so there is nothing else to install.

```sh
make dev-db        # Postgres 19 on 127.0.0.1:55432
make dev-migrate   # apply the schema
make dev-serve     # web server on :8080 (/healthz, /readyz)
make dev-worker    # background jobs
make test          # all tests; integration tests start their own Postgres in Docker
make test-unit     # only the tests that need no Docker
make lint
make help          # every target
```

## Layout

- `backend/cmd/cs-playbook`: the one binary (`serve`, `worker`, `migrate`, `version`).
- `backend/internal/cli`: the commands and the wiring between packages.
- `backend/internal/platform`: config, logging, database, HTTP plumbing, jobs (River), migrations.
- `backend/internal/events`: the outbox. A use case publishes events in its own transaction; each subscriber gets them through its own River job.
- `backend/migrations`: goose migrations, `NNNNN_<module>_<what>.sql`. Each module owns a Postgres schema.

## Configuration

All settings are `CSP_*` environment variables; an unknown one is an error. Secrets can come from a file instead: `CSP_DATABASE_URL_FILE=/run/secrets/db-url`.

| Variable | Default | |
|---|---|---|
| `CSP_DATABASE_URL` | required | Postgres connection URL (secret) |
| `CSP_HTTP_ADDR` | `:8080` | listen address of `serve` |
| `CSP_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `CSP_LOG_FORMAT` | `json` | `json` or `text` |

`serve` and `worker` refuse to start while migrations are pending; run `cs-playbook migrate up` first.

## Tests

Integration tests use [pgtest](../backend/internal/testutil/pgtest): one Postgres container per test package and a fresh database per test, cloned from a migrated template. `make test-clean` removes containers an interrupted run left behind.
