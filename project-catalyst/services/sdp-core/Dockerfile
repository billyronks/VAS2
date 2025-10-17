FROM golang:1.22-alpine AS builder
WORKDIR /workspace
COPY go.mod ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/sdp-core

FROM gcr.io/distroless/base-debian12
COPY --from=builder /out/sdp-core /usr/bin/sdp-core
USER nonroot:nonroot
ENTRYPOINT ["/usr/bin/sdp-core"]
