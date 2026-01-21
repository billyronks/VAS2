FROM golang:1.22-alpine AS builder
WORKDIR /app

# Install dependencies  
RUN apk add --no-cache git

# Create go.mod inline
RUN echo 'module cdr-writer\ngo 1.22\nrequire (\n\tgithub.com/segmentio/kafka-go v0.4.47\n\tgo.mongodb.org/mongo-driver v1.13.1\n)' > go.mod

# Copy source
COPY main.go .

# Download deps and build
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o /cdr-writer .

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /cdr-writer /cdr-writer
ENTRYPOINT ["/cdr-writer"]
