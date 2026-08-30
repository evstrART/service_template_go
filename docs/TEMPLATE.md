# Post-bootstrap checklist

`scripts/bootstrap.sh` handles the module path, service name, component removal
and the first commit. Everything below is left for you on purpose.

## Required

- [ ] **`GOPRIVATE`** — add `github.com/evstrART/*` to your environment / CI so
      `go_kit` resolves.
- [ ] **`cmd/main.go`** — swagger annotations (`@Title`, `@Description`,
      `@Server`, `@Security`) and the `debug` global flag default (`true`).
- [ ] **`api/rest/server/server.go`** — `APIPrefix` / `APIVersion`, and replace
      the demo `ping` route (`handlers.go`).
- [ ] **Flag defaults** in `cmd/server/*_flags.go` and `cmd/migrate/flags.go`
      (Postgres password, Redis sentinels, `mq-host`, `auth-host`, …). None of
      these are secrets-safe defaults.

## Infra / delivery

- [ ] **`zarf/docker/Dockerfile`** — base image (currently public
      `alpine:3.22`), healthcheck host/port, exposed port.
- [ ] **`.ci/build.groovy`** — pipeline is a stub (`##TODO: add ci/cd`).
- [ ] **`internal/data/schema/migrations/`** — `000001_initial.{up,down}.sql`
      are empty; write your real schema (kept only if Postgres was not dropped).

## Architecture

- [ ] Fill in `internal/core`, `internal/service`, `internal/data/store`,
      `internal/data/qobject` (currently just `.gitkeep`).
- [ ] `.go-arch-lint.yml` — adjust component rules as the layout grows
      (`make lint-arch`).
- [ ] Re-run `make wire` after you add real providers/injectors.

## Handy targets

| command            | what                                    |
|--------------------|-----------------------------------------|
| `make run`         | `go run cmd/main.go server`             |
| `make lint-all`    | `fmt` + `golangci-lint` + `lint-arch`   |
| `make wire`        | regenerate `api/inject/wire_gen.go`     |
| `make tests`       | `go test ./...`                         |
| `make docker`      | build image (`zarf/docker/Dockerfile`)  |
