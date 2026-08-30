ARG GO_BASE_VERSION=1.26.3
ARG GO_BASE_IMAGE=alpine

FROM golang:${GO_BASE_VERSION}-${GO_BASE_IMAGE} AS build

WORKDIR /src

COPY . .

# Build
RUN go build -o ./app ./cmd/main.go

# Run service
FROM harbor.dev.yadro.com/external/alpine:3.22.1

COPY --from=build /src/app ./app

USER nobody:nogroup

CMD ["./app"]

# TODO: fix healthcheck to your path
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD curl -f http://0.0.0.0:9008/service_tpl_go/api/v1/ping || exit 1
