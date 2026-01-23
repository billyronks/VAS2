FROM golang:1.24-alpine AS builder
WORKDIR /app

# Copy shared pkg
COPY pkg ./pkg

# Copy source
COPY services/routing ./services/routing

# Set workdir to match repo structure
WORKDIR /app/services/routing

# Download & Tidy
RUN go mod tidy
RUN go mod download

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o /routing-module .

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /routing-module /routing-module
EXPOSE 8091
ENTRYPOINT ["/routing-module"]
