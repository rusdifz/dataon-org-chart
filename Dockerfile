# syntax=docker/dockerfile:1.7
# ---------- Build stage ----------
FROM golang:1.26-alpine AS build

ARG VERSION=dev
ARG BUILD_TIME

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

COPY . .

ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build \
      -buildvcs=false \
      -trimpath \
      -ldflags "-s -w -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME}" \
      -o /out/app \
      ./cmd

# ---------- Runtime stage ----------
FROM alpine:3.20 AS runtime

RUN apk add --no-cache ca-certificates tzdata curl \
 && addgroup -S app -g 10001 \
 && adduser  -S app -G app -u 10001

ENV TZ=UTC \
    APP_PORT=8001

WORKDIR /app

COPY --from=build /out/app /app/app
COPY --from=build /src/migrations /app/migrations
COPY --from=build /src/views /app/views

RUN chown -R app:app /app
USER app:app

EXPOSE 8001

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD curl -fsS "http://localhost:${PORT:-${APP_PORT:-8001}}/health" || exit 1

ENTRYPOINT ["/app/app"]
CMD ["serve"]