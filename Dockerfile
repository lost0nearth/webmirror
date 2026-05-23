# syntax=docker/dockerfile:1.7

# ---- Build stage ----------------------------------------------------------
FROM golang:1.25-alpine AS builder

WORKDIR /src

# Cache module downloads in their own layer so source changes don't refetch.
COPY go.mod go.sum ./
RUN go mod download

# Build a fully-static binary (no CGO) with stripped symbols and trimmed paths.
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 GOOS=linux go build \
        -trimpath \
        -ldflags="-s -w" \
        -o /out/webmirror ./cmd/webmirror

# ---- Runtime stage --------------------------------------------------------
# distroless/static-debian12 contains only ca-certificates, tzdata, and the
# binary we copy in. No shell, no package manager — minimal attack surface.
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /workdir

COPY --from=builder /out/webmirror /usr/local/bin/webmirror

# Binary defaults (urls.txt, cookies.json, pages/) are relative paths and
# resolve under WORKDIR=/workdir, where the Makefile bind-mounts host files.
ENTRYPOINT ["/usr/local/bin/webmirror"]
