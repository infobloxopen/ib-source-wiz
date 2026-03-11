# syntax=docker/dockerfile:1

# ── Stage 1: Build ──────────────────────────────────────────
FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS builder

ARG TARGETOS
ARG TARGETARCH

WORKDIR /src

# Cache dependency downloads
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Build static binary for the target platform
COPY . .
ARG VERSION=development
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath \
    -ldflags="-s -w -X github.com/infobloxopen/ibcq-source-wiz/plugin.Version=${VERSION}" \
    -o /out/ibcq-source-wiz .

# ── Stage 2: Runtime ────────────────────────────────────────
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /out/ibcq-source-wiz /ibcq-source-wiz

EXPOSE 7777

ENTRYPOINT ["/ibcq-source-wiz"]
CMD ["serve", "--address", "[::]:7777"]
