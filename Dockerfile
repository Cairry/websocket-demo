FROM registry.js.design/library/golang:1.23.3-otel-amd64 AS builder

ENV GOPROXY=https://goproxy.cn,direct

RUN mkdir -p /app

WORKDIR /app

COPY . .

RUN go mod download && \
    go mod tidy && \
    go build -o websocket . && \
    chmod 777 websocket

FROM registry.js.design/base/ubuntu:22.04-amd64

WORKDIR /app

COPY --from=builder /app/websocket /app/websocket

WORKDIR /app

CMD ["/app/websocket"]
