FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY ./go.mod ./go.sum ./
RUN apk add git
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

RUN --mount=type=cache,target=/go/bin \
    go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest && \
    $GOPATH/bin/sqlc generate

RUN go build -o kinobot-server ./cmd

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/kinobot-server .
COPY --from=builder /app/database/migrations ./database/migrations
CMD ["./kinobot-server"]
