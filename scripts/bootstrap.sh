#!/usr/bin/env bash
#
# bootstrap.sh — turn this template into a fresh service with a clean git history.
#
# Usage:
#   ./scripts/bootstrap.sh                      # full service, module from git origin
#   ./scripts/bootstrap.sh --module github.com/you/my-svc [--name my-svc] \
#       [--no-postgres] [--no-redis] [--no-mq] [--no-grpc] \
#       [--no-git] [--force]
#
# With no --module it is derived from `git remote get-url origin`, or failing
# that from $MODULE_PREFIX (default github.com/evstrART) + the directory name.
# --name defaults to the last segment of the module.
#
# What it does:
#   1. rewrites the Go module path (service_tpl_go -> module)
#   2. rewrites the service name placeholder (service-template -> name)
#   3. removes the infrastructure components you opted out of
#   4. runs `go mod tidy && go mod vendor && gofmt && go build ./...`
#   5. deletes template-only files (this script, README, docs/)
#   6. re-initialises git with a single "chore: bootstrap" commit
#
set -euo pipefail

# ------------------------------------------------------------------ helpers ---
MODULE_TOKEN="service_tpl_go"
NAME_TOKEN="service-template"

err()  { printf '\033[31m%s\033[0m\n' "$*" >&2; }
info() { printf '\033[36m%s\033[0m\n' "$*"; }
die()  { err "$*"; exit 1; }

usage() { sed -n '3,21p' "$0" | sed 's/^# \{0,1\}//'; exit "${1:-0}"; }

# portable in-place sed
if sed --version >/dev/null 2>&1; then SEDI=(sed -i); else SEDI=(sed -i ''); fi
sedi() { "${SEDI[@]}" "$@"; }

# ------------------------------------------------------------------- args ------
MODULE=""
NAME=""
NO_POSTGRES=0
NO_REDIS=0
NO_MQ=0
NO_GRPC=0
DO_GIT=1
FORCE=0

while [ $# -gt 0 ]; do
	case "$1" in
		--module) MODULE="${2:-}"; shift 2 ;;
		--module=*) MODULE="${1#*=}"; shift ;;
		--name) NAME="${2:-}"; shift 2 ;;
		--name=*) NAME="${1#*=}"; shift ;;
		--no-postgres) NO_POSTGRES=1; shift ;;
		--no-redis) NO_REDIS=1; shift ;;
		--no-mq) NO_MQ=1; shift ;;
		--no-grpc) NO_GRPC=1; shift ;;
		--no-git) DO_GIT=0; shift ;;
		--force) FORCE=1; shift ;;
		-h|--help) usage 0 ;;
		*) die "unknown argument: $1 (see --help)" ;;
	esac
done

[ -f "go.mod" ] && [ -d "api/inject" ] || die "run this from the repository root"

# derive the module path when it was not passed explicitly
if [ -z "$MODULE" ]; then
	origin="$(git remote get-url origin 2>/dev/null || true)"
	if [ -n "$origin" ]; then
		# git@host:owner/repo.git | https://[user@]host/owner/repo.git -> host/owner/repo
		MODULE="$(printf '%s\n' "$origin" \
			| sed -e 's#^git@\([^:]*\):#\1/#' \
			      -e 's#^[a-zA-Z][a-zA-Z0-9+.-]*://##' \
			      -e 's#^[^/]*@##' \
			      -e 's#\.git$##' \
			      -e 's#/*$##')"
	else
		MODULE="${MODULE_PREFIX:-github.com/evstrART}/$(basename "$PWD")"
	fi
	info "module auto-detected: $MODULE"
fi

case "$MODULE" in
	*/*) : ;;
	*) die "could not derive a module path; pass --module github.com/you/my-svc" ;;
esac

# default --name = last path segment of the module, sanitised to kebab-case
if [ -z "$NAME" ]; then
	NAME="$(basename "$MODULE" | tr '_ ' '--' | tr '[:upper:]' '[:lower:]')"
fi

if [ "$FORCE" -eq 0 ] && [ -n "$(git status --porcelain 2>/dev/null || true)" ]; then
	die "working tree is dirty; commit/stash first or pass --force"
fi

info "module : $MODULE"
info "name   : $NAME"
info "drop   :$([ $NO_POSTGRES = 1 ] && echo ' postgres')$([ $NO_REDIS = 1 ] && echo ' redis')$([ $NO_MQ = 1 ] && echo ' mq')$([ $NO_GRPC = 1 ] && echo ' grpc')"
echo

# --------------------------------------------------------- 1. rename tokens ---
info "==> rewriting module path and service name"

# service name placeholder -> --name  (in code, Dockerfile, Makefile, arch-lint)
while IFS= read -r f; do
	[ -n "$f" ] && sedi "s|${NAME_TOKEN}|${NAME}|g" "$f"
done < <(grep -rl --exclude-dir=vendor --exclude-dir=.git -F "$NAME_TOKEN" . 2>/dev/null || true)

# module path -> --module  (only Go sources + go.mod)
while IFS= read -r f; do
	[ -n "$f" ] && sedi "s|${MODULE_TOKEN}|${MODULE}|g" "$f"
done < <(find . -path ./vendor -prune -o -type f \( -name '*.go' -o -name 'go.mod' \) -print)

# ------------------------------------------------------- 2. drop components ---
drop_flags() { # $1 = "authFlags" — removes it from slices.Concat(...) in run.go
	sedi "s|, $1||g" cmd/server/run.go
}
drop_provider() { # $1 = "grpcProviderSet" — removes its line from inject_services.go
	sedi "/[[:space:]]*$1,/d" api/inject/inject_services.go
}

if [ "$NO_POSTGRES" -eq 1 ]; then
	info "==> removing postgres + migrate"
	rm -f api/inject/postgres.go cmd/server/postgres_flags.go
	rm -rf cmd/migrate internal/data/schema
	drop_provider postgresProviderSet
	drop_flags postgresFlags
	# drop the migrate subcommand from cmd/main.go
	sedi '/cmd\/migrate"/d' cmd/main.go
	sedi '/&migrate\.Cmd,/d' cmd/main.go
fi

if [ "$NO_REDIS" -eq 1 ]; then
	info "==> removing redis"
	rm -f api/inject/redis.go cmd/server/redis_flags.go
	drop_provider redisProviderSet
	drop_flags redisFlags
fi

if [ "$NO_MQ" -eq 1 ]; then
	info "==> removing mq"
	rm -f api/inject/mq.go cmd/server/rabbitmq_flags.go
	rm -rf api/mq
	drop_provider mqProviderSet
	drop_flags rabbitmqFlags
fi

if [ "$NO_GRPC" -eq 1 ]; then
	info "==> removing grpc auth client"
	rm -f api/inject/grpc.go cmd/server/auth_flags.go
	rm -rf api/grpc
	drop_provider grpcProviderSet
	drop_flags authFlags
fi

# ---------------------------------------------------------- 3. tidy + build ---
info "==> go mod tidy && go mod vendor"
export GOFLAGS="${GOFLAGS:-} -mod=mod"
# both template repos are private
export GOPRIVATE="${GOPRIVATE:+$GOPRIVATE,}github.com/evstrART/*"
go mod tidy
go mod vendor

info "==> gofmt"
gofmt -w cmd api internal version 2>/dev/null || true
# keep the repo's //nolint (no space) convention
while IFS= read -r f; do
	[ -n "$f" ] && sedi 's|// nolint|//nolint|g' "$f"
done < <(grep -rl --include='*.go' -F '// nolint' cmd api internal 2>/dev/null || true)

info "==> go build ./..."
if ! go build ./...; then
	err "build failed — fix the errors above, then re-run with --force (git was left untouched)"
	exit 1
fi

# ------------------------------------------------------ 4. template cleanup ---
info "==> removing template-only files"
rm -rf scripts docs
rm -f README.md

cat > README.md <<EOF
# $NAME

## Local run

\`\`\`sh
make run
\`\`\`

## Layout

- \`cmd/\`               — entrypoint and CLI commands
- \`api/\`               — transport layer (REST, DI wiring)
- \`internal/core\`      — domain types
- \`internal/service\`   — business logic
- \`internal/data\`      — stores / query objects
EOF

# drop the bootstrap target from the Makefile
sedi '/^bootstrap:/,/bootstrap\.sh/d' Makefile
sedi 's/, bootstrap$//' Makefile

# ------------------------------------------------------------- 5. re-init git --
if [ "$DO_GIT" -eq 1 ]; then
	info "==> re-initialising git"
	ORIGIN_URL="$(git remote get-url origin 2>/dev/null || true)"
	BRANCH="$(git symbolic-ref --quiet --short HEAD 2>/dev/null || echo main)"
	rm -rf .git
	git init -q -b "$BRANCH"
	git add -A
	git commit -q -m "chore: bootstrap from service_template_go"
	if [ -n "$ORIGIN_URL" ]; then
		git remote add origin "$ORIGIN_URL"
		info "done — single commit on '$BRANCH'; origin kept ($ORIGIN_URL)."
		info "push with:  git push -f origin $BRANCH"
	else
		info "done — single commit on '$BRANCH'. Add your remote, then:  git push -f origin $BRANCH"
	fi
	git --no-pager log --oneline
else
	info "done (git left untouched, --no-git)"
fi
