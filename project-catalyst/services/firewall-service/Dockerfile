FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY pkg ./pkg
COPY services/firewall-service ./services/firewall-service
WORKDIR /app/services/firewall-service

ENV GOWORK=off

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /firewall-service .

FROM gcr.io/distroless/static-debian12

COPY --from=builder /firewall-service /

EXPOSE 8083

CMD ["/firewall-service"]
