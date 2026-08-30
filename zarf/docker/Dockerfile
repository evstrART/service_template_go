ARG GO_BASE_VERSION=1.26.3
ARG GO_BASE_IMAGE=alpine

FROM golang:${GO_BASE_VERSION}-${GO_BASE_IMAGE} AS build

WORKDIR /src

COPY . .

# Build
RUN go build -o ./app ./cmd/main.go

# Run service
# TODO: point this at your own base image / registry mirror if needed.
FROM alpine:3.22

COPY --from=build /src/app ./app

USER nobody:nogroup

CMD ["./app"]

# TODO: fix healthcheck host/port to match your server-host / server-metrics-port.
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD curl -f http://0.0.0.0:8080/service-template/api/v1/ping || exit 1
