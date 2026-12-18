FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY src/go.mod ./
RUN go mod download

COPY src/ ./
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/main.go

FROM alpine:3.21

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app \
    && mkdir -p /app/uploads \
    && chown -R app:app /app

COPY --from=builder /app/server ./server

USER app

EXPOSE 8080

CMD ["./server"]
