# Development

Needs Go (the version in `go.mod`), podman with its user socket (`systemctl --user enable --now podman.socket`) and golangci-lint. `podman compose` also needs a compose provider: Docker Compose, or podman-compose 1.6 or later (older ones lack `--wait`). Code generators (oapi-codegen, sqlc) run through `go tool`, so there is nothing else to install. Docker works too: add `ENGINE=docker` to the make commands.

```sh
make dev-db        # Postgres 19 on 127.0.0.1:55432
make dev-migrate   # apply the schema
make dev-serve     # web server on :8080 (/api/v1, /healthz, /readyz)
make dev-worker    # background jobs
make test          # all tests; integration tests start their own Postgres container
make test-unit     # only the tests that need no container engine
make lint
make gen           # regenerate code after changing api/openapi.yaml or a queries.sql
make help          # every target
```

## Layout

- `backend/cmd/cs-playbook`: the one binary (`serve`, `worker`, `migrate`, `version`).
- `api/openapi.yaml`: the API contract. The Go server and, later, the web client are generated from it.
- `backend/internal/api`: serves the API under `/api/v1`; `apigen` holds the generated code.
- `backend/internal/cli`: the commands and the wiring between packages.
- `backend/internal/platform`: config, logging, database, HTTP plumbing, jobs (River), migrations.
- `backend/internal/events`: the outbox. A use case publishes events in its own transaction; each subscriber gets them through its own River job.
- `backend/migrations`: goose migrations, `NNNNN_<module>_<what>.sql`. Each module owns a Postgres schema.

## API

To add an operation:

1. Describe it in `api/openapi.yaml` and run `make gen`. The build now fails: `api.Server` lacks the new method.
2. Implement the method in the module's handler set, which `api.Server` embeds.
3. Test it through [apitest](../backend/internal/testutil/apitest), which checks every response against the spec.

Requests are validated against the spec before a handler runs. Request bodies are capped at 1 MiB (413 beyond), and an operation without a request body never has one read. A handler returns `apperr` errors for failures the user can act on: they become 400, 401, 403, 404 or 409. Any other error becomes a 500 whose cause only the log sees. Every error response is an RFC 9457 problem (`application/problem+json`) with the request id.

A test checks the spec's conventions:

- every operation has an `operationId`, a tag and `default: {$ref: "#/components/responses/Problem"}`
- error responses use that Problem response
- enums are `type: string` with `enum` (a `oneOf` of `const` values generates a struct)
- nullable values are `type: [T, "null"]`
- property names are camelCase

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
