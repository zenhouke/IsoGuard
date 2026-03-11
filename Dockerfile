# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app
RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o isoguard cmd/server/main.go

# Run stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata iptables iproute2 wireguard-tools

# Timezone
RUN cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && echo "Asia/Shanghai" > /etc/timezone

WORKDIR /app

# Copy binary and configs
COPY --from=builder /app/isoguard .
COPY --from=builder /app/configs ./configs

# Persistent data directory
RUN mkdir -p /app/data /etc/wireguard

EXPOSE 8080

# The tool requires root privileges for network namespace and wireguard operations
CMD ["./isoguard"]
