FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.work .
COPY go.work.sum .
COPY project-catalyst/pkg ./project-catalyst/pkg
COPY project-catalyst/services/workflow-engine ./project-catalyst/services/workflow-engine

WORKDIR /app/project-catalyst/services/workflow-engine
RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -o /workflow-engine .

FROM gcr.io/distroless/static-debian12

COPY --from=builder /workflow-engine /

EXPOSE 8080

CMD ["/workflow-engine"]
