FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY ../../pkg ../pkg
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /broadcast-manager .

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /broadcast-manager /broadcast-manager
EXPOSE 8093
ENTRYPOINT ["/broadcast-manager"]
