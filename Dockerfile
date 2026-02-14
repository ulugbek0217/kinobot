FROM golang:1.26-alpine AS builder

WORKDIR /app
# COPY ./go.mod ./go.sum ./build/
COPY . .
RUN go mod tidy


RUN go build -o kinobot-server ./cmd

CMD [ "./kinobot-server" ]
