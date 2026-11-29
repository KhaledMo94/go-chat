FROM golang:1.27.4-alpine AS base

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

FROM base AS development

RUN go install github.com/air-verse/air@v1.67.4

CMD ["air", "-c", ".air.toml"]

FROM base AS builder

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

FROM alpine:3.22 AS runtime

RUN addgroup -S app && adduser -S -G app app \
    && mkdir -p /app/logs \
    && chown app:app /app/logs

WORKDIR /app
COPY --from=builder /server ./server

USER app
ENTRYPOINT ["./server"]
