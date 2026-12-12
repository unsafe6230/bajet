# Build the SPA in a Bun environment.
FROM oven/bun:1.4.3 AS frontend

WORKDIR /src

COPY package.json bun.lock ./
RUN bun install --frozen-lockfile

COPY . .
RUN bun run build

# Build the Go binaries.
FROM golang:1.27-bookworm AS builder

WORKDIR /src

ARG VERSION=dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=frontend /src/public ./public

RUN CGO_ENABLED=1 GOOS=linux go build -trimpath \
      -ldflags="-s -w -X bajet/internal/bootstrap.buildVersion=${VERSION}" \
      -o /out/bajet ./cmd/bajet
RUN CGO_ENABLED=1 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate
RUN mkdir -p /out/data

FROM gcr.io/distroless/cc-debian13:nonroot AS runtime

WORKDIR /app

COPY --from=builder --chown=nonroot:nonroot /out/bajet ./bajet
COPY --from=builder --chown=nonroot:nonroot /out/migrate ./migrate
COPY --from=builder --chown=nonroot:nonroot /src/public ./public
COPY --from=builder --chown=nonroot:nonroot /out/data /data

ENV APP_ENV=production \
    APP_ADDR=:8080 \
    APP_BASE_URL=http://localhost:8080 \
    APP_DATA_DIR=/data \
    APP_AUTO_MIGRATE=true

VOLUME /data
EXPOSE 8080

USER nonroot:nonroot

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD ["/app/bajet", "healthcheck"]

ENTRYPOINT ["/app/bajet"]
