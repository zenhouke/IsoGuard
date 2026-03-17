# Build Stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache make git

# Copy source code
COPY . .

# Build server binary
RUN make build-server

# Runtime Stage
FROM alpine:latest

# Install runtime dependencies:
# - wireguard-tools: handle wg interfaces
# - iproute2: handle network namespaces (ip netns)
# - iptables: handle NAT/Forwarding rules
RUN apk add --no-cache wireguard-tools iproute2 iptables ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/bin/isoguard-server /usr/local/bin/isoguard-server

# Create default directories
RUN mkdir -p /etc/isoguard /var/lib/isoguard

# The server requires root to manage netns and wireguard
ENTRYPOINT ["isoguard-server"]
CMD ["--config", "/etc/isoguard/server.yaml"]
