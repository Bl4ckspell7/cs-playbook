BINARY  := bin/cs-playbook
# The browser tests' binary: the web app inside and the dev sign-in on. Never ship it.
E2E_BINARY := bin/cs-playbook-e2e
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -s -w \
	-X main.version=$(VERSION) \
	-X main.commit=$(COMMIT) \
	-X main.date=$(DATE)

# Container engine for the integration tests and the dev database: podman, or ENGINE=docker.
ENGINE ?= podman
ifeq ($(ENGINE),podman)
# testcontainers speaks the Docker API, which podman serves on its own socket.
TEST_ENV = DOCKER_HOST=unix://$$(podman info --format '{{.Host.RemoteSocket.Path}}')
endif

OAPI_CONFIG := backend/internal/api/apigen/oapi-codegen.yaml
OAPI_OUT    := backend/internal/api/apigen/api.gen.go
API_TYPES   := web/src/lib/api/schema.d.ts

PG_IMAGE := $(shell sed -n 's/^const Image = "\(.*\)"$$/\1/p' backend/internal/testutil/pgtest/pgtest.go)

# Matches deploy/compose.dev.yml; local-only credentials.
DEV_DATABASE_URL ?= postgres://cs_playbook:cs_playbook@127.0.0.1:55432/cs_playbook?sslmode=disable
# Where you open the app in development: Vite, which sends /api and /auth on to the Go server.
DEV_PUBLIC_URL   ?= http://localhost:5173
# "cs-playbook development key only": public, so for development only.
DEV_FIELD_KEY    ?= Y3MtcGxheWJvb2sgZGV2ZWxvcG1lbnQga2V5IG9ubHk=
DEV_ENV          = CSP_DATABASE_URL='$(DEV_DATABASE_URL)' CSP_PUBLIC_URL='$(DEV_PUBLIC_URL)' \
	CSP_FIELD_KEY='$(DEV_FIELD_KEY)' CSP_LOG_FORMAT=text
DEV_COMPOSE      := $(ENGINE) compose -f deploy/compose.dev.yml

# The browser tests get a database of their own on the dev Postgres, new for each run.
E2E_DB           := cs_playbook_e2e
E2E_DATABASE_URL ?= postgres://cs_playbook:cs_playbook@127.0.0.1:55432/$(E2E_DB)?sslmode=disable

# Its browsers belong to one Playwright version; web/package.json pins @playwright/test to the same.
# renovate: datasource=docker depName=mcr.microsoft.com/playwright
PLAYWRIGHT_IMAGE := mcr.microsoft.com/playwright:v1.66.1-noble@sha256:6e51ecafc37cbc4a35e851b5610767561f89e7f0de7d2e91032b74a24f854199

# Optional CPU list for the browsers (E2E_CPUS=0-5). Applied inside the container: the container
# runtime drops an affinity set around make.
E2E_CPUS ?=

# The reports the test container writes into web/ belong to whoever runs make. Rootless Docker
# already maps the container's root to you; rootful Docker needs your ids.
ifeq ($(ENGINE),podman)
E2E_USER = --userns=keep-id
else
E2E_USER = $(if $(findstring rootless,$(shell $(ENGINE) info -f '{{.SecurityOptions}}' 2>/dev/null)),,--user $$(id -u):$$(id -g) -e HOME=/tmp)
endif

.PHONY: help build build-go build-e2e gen gen-go gen-web test test-unit test-clean pull-test-image lint fmt vet \
	tidy check-gen check-gen-go check-gen-web common-passwords web-install web-build web-check web-dev e2e e2e-db \
	dev dev-db dev-db-down dev-migrate dev-serve dev-worker dev-bootstrap dev-reset-password clean

## help: list targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //'

## build: compile the binary, with the web app inside, into ./bin
build: web-build
	CGO_ENABLED=0 go build -tags embedui -trimpath -ldflags="$(LDFLAGS)" -o $(BINARY) ./backend/cmd/cs-playbook

## build-go: compile the binary without the web app (no Bun or Node needed)
build-go:
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(BINARY) ./backend/cmd/cs-playbook

# The binary for the browser tests, with the dev sign-in.
build-e2e: web-build
	CGO_ENABLED=0 go build -tags embedui,devlogin -trimpath -ldflags="$(LDFLAGS)" -o $(E2E_BINARY) ./backend/cmd/cs-playbook

## gen: regenerate the API server and the web app's API types (from api/openapi.yaml) and the query code
gen: gen-go gen-web

## common-passwords: download the pinned common-password list again and rebuild the bundled file
common-passwords:
	go run ./backend/internal/modules/identity/adapters/commonpw/gen

## gen-go: regenerate only the Go code (no Bun needed)
gen-go:
	go tool oapi-codegen -config $(OAPI_CONFIG) api/openapi.yaml > $(OAPI_OUT).tmp \
		&& mv $(OAPI_OUT).tmp $(OAPI_OUT) || { rm -f $(OAPI_OUT).tmp; exit 1; }
	go tool sqlc generate

gen-web:
	cd web && bun run --silent gen:api > ../$(API_TYPES).tmp \
		&& mv ../$(API_TYPES).tmp ../$(API_TYPES) || { rm -f ../$(API_TYPES).tmp; exit 1; }

## check-gen: fail if generated code on disk differs from what the generators would write
check-gen: check-gen-go check-gen-web

check-gen-go:
	go tool oapi-codegen -config $(OAPI_CONFIG) api/openapi.yaml | diff -u $(OAPI_OUT) -
	go tool sqlc diff

check-gen-web:
	cd web && bun run --silent gen:api | diff -u ../$(API_TYPES) -

## test: run every Go test with the race detector (integration tests need podman, or ENGINE=docker)
test: pull-test-image
	$(TEST_ENV) go test -race ./...

## test-unit: run only the Go tests that need no container engine
test-unit:
	go test -race -short ./...

# The engine's CLI pulls a missing test image first: testcontainers pulls through the API, which can
# fail on a stale registry login that the CLI gets past. A present image needs no network.
pull-test-image:
	@$(ENGINE) image inspect $(PG_IMAGE) >/dev/null 2>&1 || $(ENGINE) pull -q $(PG_IMAGE) >/dev/null

## test-clean: remove test containers left behind by an interrupted run
test-clean:
	$(ENGINE) ps -aq --filter label=cs-playbook.test=true | xargs -r $(ENGINE) rm -f

## lint: run golangci-lint
lint:
	golangci-lint run

## fmt: format all Go sources
fmt:
	golangci-lint fmt

## vet: run go vet
vet:
	go vet ./...

## tidy: sync go.mod and go.sum
tidy:
	go mod tidy

## web-install: install the web app's packages, and the API type generator's
web-install:
	cd web && bun install --frozen-lockfile
	cd web/tools/api-types && bun install --frozen-lockfile

## web-build: build the web app into web/build
web-build:
	cd web && bun run build

## web-check: type check (TypeScript and Svelte), lint, formatting and unit tests of the web app
web-check:
	cd web && bun check && bun run lint && bun fmt --no-script --check && bun test

## e2e: build, then run the browser tests in the Playwright image (E2E_ARGS="--project=phone -g theme")
# label=disable: on SELinux hosts the container may not read the mounted repo otherwise.
e2e: build-e2e e2e-db
	$(ENGINE) run --rm --init --ipc=host --network host --security-opt label=disable $(E2E_USER) \
		-v "$(CURDIR):$(CURDIR)" -w "$(CURDIR)/web" \
		-e CI -e CSP_DATABASE_URL='$(E2E_DATABASE_URL)' \
		$(PLAYWRIGHT_IMAGE) $(if $(E2E_CPUS),taskset -c $(E2E_CPUS)) \
		node node_modules/@playwright/test/cli.js test $(E2E_ARGS)

e2e-db: build-e2e dev-db
	$(DEV_COMPOSE) exec -T postgres dropdb -U cs_playbook --if-exists --force $(E2E_DB)
	$(DEV_COMPOSE) exec -T postgres createdb -U cs_playbook $(E2E_DB)
	CSP_DATABASE_URL='$(E2E_DATABASE_URL)' CSP_LOG_FORMAT=text $(E2E_BINARY) migrate up

## web-dev: run the web app on :5173 with Vite; it sends /api to dev-serve on :8080
web-dev:
	cd web && bun run dev

## dev: start Postgres, migrate, then run the Go server and Vite side by side (Ctrl-C stops both)
dev: dev-db dev-migrate
	$(MAKE) -j2 dev-serve web-dev

## dev-db: start the local Postgres
dev-db:
	$(DEV_COMPOSE) up -d --wait

## dev-db-down: stop the local Postgres (the data volume stays)
dev-db-down:
	$(DEV_COMPOSE) down

## dev-migrate: migrate the local database
dev-migrate:
	$(DEV_ENV) go run ./backend/cmd/cs-playbook migrate up

## dev-serve: run the web server against the local database, with the dev sign-in
dev-serve:
	$(DEV_ENV) go run -tags devlogin ./backend/cmd/cs-playbook serve

## dev-worker: run the worker against the local database
dev-worker:
	$(DEV_ENV) go run ./backend/cmd/cs-playbook worker

## dev-bootstrap: print the link that makes the first admin of the local database (ARGS=--force for another)
dev-bootstrap:
	$(DEV_ENV) go run -tags devlogin ./backend/cmd/cs-playbook bootstrap $(ARGS)

## dev-reset-password: print a link that sets a new password for an account of the local database (ARGS=<username>)
dev-reset-password:
	$(DEV_ENV) go run -tags devlogin ./backend/cmd/cs-playbook reset-password $(ARGS)

## clean: remove build output
clean:
	rm -rf bin coverage.out web/build
