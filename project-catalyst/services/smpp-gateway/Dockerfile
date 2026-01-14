FROM golang:1.24-alpine AS builder
RUN apk add --no-cache git

WORKDIR /app

# Copy the entire workspace to leverage go.work


COPY services/sdp-core/go.mod services/sdp-core/
COPY services/interactive-gateway/go.mod services/interactive-gateway/
COPY services/smpp-gateway/go.mod services/smpp-gateway/
COPY pkg/go.mod pkg/

# Download dependencies
WORKDIR /app/services/smpp-gateway
RUN go mod download

# Copy source code
WORKDIR /app
COPY . .
RUN rm -f /app/go.work /app/go.work.sum

# Build
WORKDIR /app/services/smpp-gateway
RUN go mod tidy
RUN go build -o /smpp-gateway .

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /smpp-gateway .
CMD ["./smpp-gateway"]
