# Golang service template

A batteries-included skeleton for a Go micro-service: `urfave/cli` entrypoint,
REST server (`go_kit/rest` + Fiber), Google Wire DI, Postgres + migrations,
Redis, RabbitMQ and a gRPC auth client — each of which can be dropped at
bootstrap time.

## Start a new service

### 1. Create the repo from the template

On GitHub: **Use this template → Create a new repository**. You get
`you/my-svc` with a single `Initial commit` and none of the template's
history. Then clone it:

```sh
git clone git@github.com:you/my-svc.git
cd my-svc
```

### 2. Bootstrap

Full service — module path and name are taken from the git `origin`:

```sh
make bootstrap
```

Partial service — pass the components to drop (optional args shown in `[ ]`,
don't type the brackets):

```sh
make bootstrap ARGS="[--no-postgres] [--no-redis] [--no-mq] [--no-grpc]"
# or call the script directly with an explicit module / name:
./scripts/bootstrap.sh --module github.com/you/my-svc [--name my-svc] [--no-mq]
```

This rewrites the module path and service name, removes the components you
opted out of, runs `go mod tidy && go mod vendor && go build ./...`, deletes
the template-only files (this README, `scripts/`, `docs/`) and re-initialises
git with a **single `chore: bootstrap` commit**, keeping your `origin` and
branch.

```sh
git push -f origin main   # overwrites GitHub's Initial commit
```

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
