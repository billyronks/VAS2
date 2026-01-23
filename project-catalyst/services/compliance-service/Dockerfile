FROM golang:1.25-alpine AS builder
WORKDIR /workspace

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata
COPY . .
RUN go mod download

# Build with optimizations
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -a -installsuffix cgo \
  -ldflags="-w -s -X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.BuildTime=${BUILD_TIME}" \
  -o /out/compliance-service \
  ./services/compliance-service

# Final stage
FROM gcr.io/distroless/static-debian12:nonroot

# Copy timezone data and CA certificates
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy binary
COPY --from=builder /out/compliance-service /usr/bin/compliance-service

# Use non-root user
USER nonroot:nonroot

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/usr/bin/compliance-service", "-health-check"]

# Expose ports
EXPOSE 8084 9094

ENTRYPOINT ["/usr/bin/compliance-service"]
