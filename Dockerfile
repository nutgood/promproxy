FROM golang:1.24-alpine as builder

WORKDIR /app

COPY . .

RUN go build -o promproxy main.go

FROM alpine:latest

COPY --from=builder /app/promproxy /usr/local/bin/promproxy

CMD ["promproxy"]