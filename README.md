# Golang service template

A batteries-included skeleton for a Go micro-service: `urfave/cli` entrypoint,
REST server (`go_kit/rest` + Fiber), Google Wire DI, Postgres + migrations,
Redis, RabbitMQ and a gRPC auth client — each of which can be dropped at
bootstrap time.

## Start a new service

### 1. Get the code without the template's history

Either use GitHub's **"Use this template"** button (Settings → *Template
repository* must be enabled on this repo), or:

```sh
git clone --depth 1 git@github.com:evstrART/service_template_go.git my-svc
cd my-svc && rm -rf .git
```

### 2. Bootstrap

```sh
./scripts/bootstrap.sh --module github.com/you/my-svc \
    [--name my-svc] \
    [--no-postgres] [--no-redis] [--no-mq] [--no-grpc]
```

This rewrites the module path and service name, removes the components you
opted out of, runs `go mod tidy && go mod vendor && go build ./...`, deletes
the template-only files (this README, `scripts/`, `docs/`) and re-initialises
git with a **single `chore: bootstrap` commit**.

> `go_kit` is a private module — make sure `GOPRIVATE=github.com/evstrART/*`
> is set and your git credentials can read it. The script exports `GOPRIVATE`
> for its own run.

### 3. Finish up

Work through [`docs/TEMPLATE.md`](docs/TEMPLATE.md) — the things bootstrap
intentionally leaves for you (swagger metadata, flag defaults, Dockerfile
registry, CI).

## Layout

| path                | purpose                                    |
|---------------------|--------------------------------------------|
| `cmd/`              | entrypoint, `server` / `migrate` commands  |
| `api/`              | transport layer: REST server, DI wiring    |
| `api/inject/*.go`   | one wire provider set per infra component  |
| `internal/core`     | domain types                               |
| `internal/service`  | business logic                             |
| `internal/data`     | stores, query objects, schema/migrations   |
| `zarf/docker`       | Dockerfile                                 |
