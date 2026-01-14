FROM golang:1.24-alpine AS builder
WORKDIR /workspace

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata
COPY . .
RUN rm -f /workspace/go.work /workspace/go.work.sum

WORKDIR /workspace/services/interactive-gateway
RUN go mod tidy && go mod download

# Build with optimizations
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -mod=mod -a -installsuffix cgo \
  -ldflags="-w -s -X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.BuildTime=${BUILD_TIME}" \
  -o /out/interactive-gateway \
  .

# Final stage
FROM gcr.io/distroless/static-debian12:nonroot

# Copy timezone data and CA certificates
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy binary
COPY --from=builder /out/interactive-gateway /usr/bin/interactive-gateway

# Use non-root user
USER nonroot:nonroot

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/usr/bin/interactive-gateway", "-health-check"]

# Expose ports
EXPOSE 8083 9093

ENTRYPOINT ["/usr/bin/interactive-gateway"]
