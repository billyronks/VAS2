FROM golang:1.25-alpine AS builder
WORKDIR /workspace
COPY go.mod ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/interactive-gateway

FROM gcr.io/distroless/base-debian12
COPY --from=builder /out/interactive-gateway /usr/bin/interactive-gateway
USER nonroot:nonroot
ENTRYPOINT ["/usr/bin/interactive-gateway"]
