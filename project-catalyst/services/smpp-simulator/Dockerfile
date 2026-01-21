FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /smpp-simulator .

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /smpp-simulator /smpp-simulator
EXPOSE 2776
ENTRYPOINT ["/smpp-simulator"]
