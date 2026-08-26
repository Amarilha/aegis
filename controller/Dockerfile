# Stage 1: Builder
FROM golang:1.23-alpine AS builder

WORKDIR /src

# Install build dependencies
RUN apk add --no-cache git make

# Copy go.mod and go.sum first for better caching
COPY controller/go.mod controller/go.sum ./
RUN go mod download

# Copy source
COPY controller/ ./

# Build static binary
RUN CGO_ENABLED=0 go build \
    -ldflags="-s -w -X main.version={{.VERSION}} -X main.commit={{.GIT_COMMIT}} -X main.date={{.BUILD_DATE}}" \
    -o /aegis-controller ./cmd/aegis-controller

# Stage 2: Distroless (non-root, minimal attack surface)
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /aegis-controller /aegis-controller

USER nonroot:nonroot

ENTRYPOINT ["/aegis-controller"]