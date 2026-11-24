# Stage 1: Build binary
FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod ./
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /chronos-server ./cmd/chronos

# Stage 2: Runtime image
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app

COPY --from=builder /chronos-server /app/chronos-server
COPY config/config.json /app/config/config.json

EXPOSE 9092 8080 9100
ENTRYPOINT ["/app/chronos-server"]
CMD ["-config", "/app/config/config.json"]
