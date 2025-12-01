FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.work .
COPY go.work.sum .
COPY pkg ./pkg
COPY services/workflow-engine ./services/workflow-engine

# Change to service directory
WORKDIR /app/services/workflow-engine

# Disable Go workspace mode
ENV GOWORK=off

RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -o /workflow-engine .

FROM gcr.io/distroless/static-debian12

COPY --from=builder /workflow-engine /

EXPOSE 8080

CMD ["/workflow-engine"]
