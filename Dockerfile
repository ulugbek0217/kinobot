FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY ./go.mod ./go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

RUN go build -o kinobot-server ./cmd

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/kinobot-server .
CMD ["./kinobot-server"]
