# Build the SPA in a Bun environment.
FROM oven/bun:1.4.3 AS frontend

WORKDIR /src

COPY package.json bun.lock ./
RUN bun install --frozen-lockfile

COPY . .
RUN bun run build

# Build the Go binaries with cgo enabled for the native PDF reader.
FROM golang:1.27.5-bookworm AS builder

WORKDIR /src

ARG VERSION=1.0.1
ARG COMMIT=unknown
ARG BUILD_DATE

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=frontend /src/public ./public

# The native PDF reader links pdf_oxide's Rust static library. The installer
# downloads it for this platform and writes the absolute paths into a file the
# build needs; `just pdf-flags` does the same on a workstation.
RUN go run github.com/yfedoseev/pdf_oxide/go/cmd/install \
      -write-flags internal/platform/pdfx \
    && sed -i \
      -e 's/^package pdfoxide$/package pdfx/' \
      -e 's|^//go:build !pdf_oxide_dev$|//go:build !pdf_oxide_stub|' \
      internal/platform/pdfx/cgo_flags.go \
    && printf '\nconst pdfOxideFlagsMissingRunJustPdfFlags = true\n' \
      >> internal/platform/pdfx/cgo_flags.go

RUN build_date="${BUILD_DATE:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}" \
    && CGO_ENABLED=1 GOOS=linux go build -trimpath \
      -ldflags="-s -w -linkmode=external -extldflags=-Wl,--gc-sections,-O1 -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.buildDate=${build_date}" \
      -o /out/bajet ./cmd/bajet \
    && mkdir -p /out/data \
    && cp "$(readlink -f "$(gcc -print-file-name=libgcc_s.so.1)")" /out/libgcc_s.so.1

FROM gcr.io/distroless/base-debian13:nonroot AS runtime

ARG VERSION=1.0.1
ARG COMMIT=unknown
ARG BUILD_DATE=unknown

LABEL org.opencontainers.image.title="Bajet" \
      org.opencontainers.image.description="Anggaran rumah tangga zero-based untuk dua orang." \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${COMMIT}" \
      org.opencontainers.image.created="${BUILD_DATE}" \
      org.opencontainers.image.source="https://forgejo/mrrizkin/bajet" \
      org.opencontainers.image.licenses="NOASSERTION"

WORKDIR /app

COPY --from=builder --chown=nonroot:nonroot /out/bajet ./bajet
COPY --from=builder --chown=nonroot:nonroot /src/public ./public
# distroless/base ships glibc but not libgcc_s, which cgo and the Rust PDF
# engine need for unwinding; cc-debian13 would add libstdc++ we never use.
COPY --from=builder --chown=nonroot:nonroot /out/libgcc_s.so.1 /usr/lib/x86_64-linux-gnu/libgcc_s.so.1
COPY --from=builder --chown=nonroot:nonroot /out/data /data

ENV APP_ENV=production \
    APP_ADDR=:8080 \
    APP_BASE_URL=http://localhost:8080 \
    APP_DATA_DIR=/data \
    APP_AUTO_MIGRATE=true

VOLUME /data
EXPOSE 8080

USER nonroot:nonroot

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["/app/bajet", "healthcheck"]

ENTRYPOINT ["/app/bajet"]
