FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY hello.go .
RUN go build -o hello.cgi hello.go

FROM alpine:3.19

RUN apk add --no-cache fcgiwrap spawn-fcgi

COPY --from=builder /app/hello.cgi /var/www/cgi-bin/hello.cgi
RUN chmod +x /var/www/cgi-bin/hello.cgi

CMD ["spawn-fcgi", "-n", "-s", "/var/run/fcgiwrap.socket", "-M", "666", "/usr/bin/fcgiwrap"]
