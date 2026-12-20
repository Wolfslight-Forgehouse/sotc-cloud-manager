# syntax=docker/dockerfile:1.7
# ---
# Multi-platform aware build — cross-compiles Go for TARGETARCH,
# runtime image pulled for the target platform automatically.
#
# Usage:
#   docker buildx build --platform linux/amd64,linux/arm64 ...
# Or for single platform:
#   docker build --platform linux/amd64 ...
# ---

# Build stage runs NATIVE on the build host (fast, no QEMU emulation)
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder

ARG TARGETARCH
ARG TARGETOS

RUN apk add --no-cache git make

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Cross-compile for target platform (amd64 from arm64 host works fine)
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} go build \
    -ldflags="-s -w -X main.version=$(git describe --tags --always --dirty 2>/dev/null || echo dev)" \
    -o swiss-otc-cloud-controller-manager \
    ./cmd/cloud-controller-manager/

# Runtime stage — pulled for target platform (no BUILDPLATFORM override here)
FROM alpine:3.25

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /build/swiss-otc-cloud-controller-manager /usr/local/bin/

ENTRYPOINT ["swiss-otc-cloud-controller-manager"]
