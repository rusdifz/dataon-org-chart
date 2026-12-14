# syntax=docker/dockerfile:1.7
# ---------- Build stage ----------
FROM golang:1.25-alpine AS build

ARG SERVICE
ARG VERSION=dev
ARG BUILD_TIME

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

COPY . .

RUN test -n "$SERVICE" || (echo "build arg SERVICE is required (e.g. example, gateway)" && exit 1)
RUN test -d "cmd/${SERVICE}" || (echo "unknown service: ${SERVICE}" && exit 1)

ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build \
      -trimpath \
      -ldflags "-s -w -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME}" \
      -o /out/app \
      ./cmd/${SERVICE}/main.go

# ---------- Runtime stage ----------
FROM alpine:3.20 AS runtime

ARG SERVICE

RUN apk add --no-cache ca-certificates tzdata curl \
 && addgroup -S app -g 10001 \
 && adduser  -S app -G app -u 10001

ENV TZ=UTC \
    APP_SERVICE=${SERVICE}

WORKDIR /app

COPY --from=build /out/app /app/app
COPY --from=build /src/migrations/${SERVICE} /app/migrations/${SERVICE}

RUN chown -R app:app /app
USER app:app

EXPOSE 8000

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD curl -fsS "http://localhost:${APP_PORT:-8000}/health" || exit 1

ENTRYPOINT ["/app/app"]
CMD ["serve"]
