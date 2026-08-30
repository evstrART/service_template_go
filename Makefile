SED_INPLACE := sed -i
UNAME_S := $(shell uname -s)

ifeq ($(UNAME_S),Darwin)
 SED_INPLACE := sed -i ''
endif

PKG_VERSION?=0.0.0
COMMIT=`git rev-parse --short HEAD`
PKG_LIST := $(shell go list ./... | grep -v -e /vendor/ -e /api/design -e /scan/logos -e /grpcapi/config/restore_validate )
GO_FILES := $(shell find . -name '*.go' | grep -v -e /vendor/ -e _test.goy)

# docker build variables
CONTAINER_NAME=
VERSION_NAME=0.1

# dev variables
DEV_VERSION=$$(git rev-list --count HEAD)

# flags
TEST_FLAGS=-count=1
BUILD_FLAGS=

.PHONY: lint, tests, coverage, docker, dev, fmt, docs-generate, wire, run, bootstrap

all: 

lint: ## Lint the files
	@golangci-lint --timeout=2m run

tests:
	go test ${TEST_FLAGS} ./...

coverage:
	go test ${TEST_FLAGS} -coverprofile=coverage.out ./...
	go tool cover -html="coverage.out"

docker: .
	docker build -f zarf/docker/Dockerfile -t ${CONTAINER_NAME}:${VERSION_NAME} .

dev:
	docker tag ${CONTAINER_NAME}:${VERSION_NAME} ${CONTAINER_NAME}:dev-${DEV_VERSION}
	docker push ${CONTAINER_NAME}:dev-${DEV_VERSION}

fmt:
	@golangci-lint fmt -v
	find . -name "*.go" -type f -exec $(SED_INPLACE) 's|// nolint|//nolint|g' {} +

docs-generate:
	rm -rf .swag
	mkdir .swag
	go-swagger3 --module-path . --main-file-path ./cmd/main.go --output .swag/swagger.json

wire:
	go run -mod=mod github.com/google/wire/cmd/wire ./api/inject/

run:
	go run cmd/main.go server

bootstrap: ## Turn this template into a new full service (module from git origin). Partial: make bootstrap ARGS="--no-redis --no-mq"
	./scripts/bootstrap.sh $(ARGS)

lint-arch:
	go-arch-lint check

lint-all:
	$(MAKE) fmt
	$(MAKE) lint
	$(MAKE) lint-arch
