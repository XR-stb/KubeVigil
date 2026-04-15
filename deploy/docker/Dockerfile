# ============================================
# KubeVigil Dockerfile - Multi-stage build
# ============================================

# Stage 1: Build the Go binary
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git make

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN make build

# Stage 2: Runtime image (minimal)
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

# Create non-root user
RUN addgroup -S kubevigil && adduser -S kubevigil -G kubevigil

WORKDIR /app

COPY --from=builder /src/bin/kubevigil /app/kubevigil

# Default config directory
RUN mkdir -p /etc/kubevigil /app/data && chown -R kubevigil:kubevigil /app

USER kubevigil

EXPOSE 9090

ENTRYPOINT ["/app/kubevigil"]
CMD ["serve", "--config", "/etc/kubevigil/kubevigil.yaml"]
