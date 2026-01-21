FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
COPY ../../pkg ../pkg
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /routing-module .

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /routing-module /routing-module
EXPOSE 8091
ENTRYPOINT ["/routing-module"]
