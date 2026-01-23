# syntax=docker/dockerfile:1.4

# Build stage
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /build

# Copy package dependencies first
COPY pkg /build/pkg

# Copy OCS service
COPY services/ocs /build/services/ocs

# Change to service directory
WORKDIR /build/services/ocs

# Disable Go workspace mode
ENV GOWORK=off

# Download dependencies
RUN go mod tidy
RUN go mod download

# Build arguments for version info
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -a -installsuffix cgo \
    -ldflags="-w -s -X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.BuildTime=${BUILD_TIME}" \
    -o /out/ocs-service .

# Final stage
FROM gcr.io/distroless/static-debian12:nonroot

# Copy timezone data
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy CA certificates
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy binary
COPY --from=builder /out/ocs-service /usr/bin/ocs-service

# Use non-root user
USER nonroot:nonroot

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/usr/bin/ocs-service", "-health-check"]

# Expose ports
EXPOSE 8086 9096 9197

# Run the service
ENTRYPOINT ["/usr/bin/ocs-service"]
