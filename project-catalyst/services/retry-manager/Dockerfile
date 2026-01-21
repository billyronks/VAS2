FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY ../../pkg ../pkg
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /retry-manager .

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /retry-manager /retry-manager
ENTRYPOINT ["/retry-manager"]
