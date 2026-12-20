BINARY  := bin/cs-playbook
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

PG_IMAGE := $(shell sed -n 's/^const Image = "\(.*\)"$$/\1/p' backend/internal/testutil/pgtest/pgtest.go)

# Matches deploy/compose.dev.yml; local-only credentials.
DEV_DATABASE_URL ?= postgres://cs_playbook:cs_playbook@127.0.0.1:55432/cs_playbook?sslmode=disable
DEV_COMPOSE      := $(ENGINE) compose -f deploy/compose.dev.yml

.PHONY: help build gen test test-unit test-clean pull-test-image lint fmt vet tidy check-gen dev-db dev-db-down dev-migrate dev-serve dev-worker clean

## help: list targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //'

## build: compile the binary into ./bin
build:
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(BINARY) ./backend/cmd/cs-playbook

## gen: regenerate the API server (from api/openapi.yaml) and the query code
gen:
	go tool oapi-codegen -config $(OAPI_CONFIG) api/openapi.yaml > $(OAPI_OUT).tmp \
		&& mv $(OAPI_OUT).tmp $(OAPI_OUT) || { rm -f $(OAPI_OUT).tmp; exit 1; }
	go tool sqlc generate

## check-gen: fail if the generated code on disk differs from what the generators would write
check-gen:
	go tool oapi-codegen -config $(OAPI_CONFIG) api/openapi.yaml | diff -u $(OAPI_OUT) -
	go tool sqlc diff

## test: run every test with the race detector (integration tests need podman, or ENGINE=docker)
test: pull-test-image
	$(TEST_ENV) go test -race ./...

## test-unit: run only the tests that need no container engine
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

## dev-db: start the local Postgres
dev-db:
	$(DEV_COMPOSE) up -d --wait

## dev-db-down: stop the local Postgres (the data volume stays)
dev-db-down:
	$(DEV_COMPOSE) down

## dev-migrate: migrate the local database
dev-migrate:
	CSP_DATABASE_URL='$(DEV_DATABASE_URL)' CSP_LOG_FORMAT=text go run ./backend/cmd/cs-playbook migrate up

## dev-serve: run the web server against the local database
dev-serve:
	CSP_DATABASE_URL='$(DEV_DATABASE_URL)' CSP_LOG_FORMAT=text go run ./backend/cmd/cs-playbook serve

## dev-worker: run the worker against the local database
dev-worker:
	CSP_DATABASE_URL='$(DEV_DATABASE_URL)' CSP_LOG_FORMAT=text go run ./backend/cmd/cs-playbook worker

## clean: remove build output
clean:
	rm -rf bin coverage.out
