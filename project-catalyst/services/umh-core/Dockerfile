FROM golang:1.25-alpine AS builder
WORKDIR /workspace
COPY go.mod ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/umh-core

FROM gcr.io/distroless/base-debian12
COPY --from=builder /out/umh-core /usr/bin/umh-core
USER nonroot:nonroot
ENTRYPOINT ["/usr/bin/umh-core"]
