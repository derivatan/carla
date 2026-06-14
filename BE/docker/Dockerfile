# Builder
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.mod
COPY go.sum go.sum
COPY vendor vendor
COPY cmd cmd
COPY internal internal
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -v -o start cmd/main.go

# Runner
FROM alpine:latest
WORKDIR /
COPY --from=builder /app/start /app/start
COPY db /app/db
EXPOSE 8081
ENTRYPOINT ["/app/start"]
