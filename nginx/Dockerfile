FROM golang:1.22-alpine AS cgi_builder

WORKDIR /app
COPY cgi/hello.go ./
RUN go build -o hello.cgi hello.go

FROM nginx:alpine

RUN apk add --no-cache fcgiwrap spawn-fcgi

COPY nginx/nginx.conf /etc/nginx/conf.d/default.conf
COPY nginx/fastcgi_params /etc/nginx/fastcgi_params
COPY --from=cgi_builder /app/hello.cgi /var/www/cgi-bin/hello.cgi
RUN chmod +x /var/www/cgi-bin/hello.cgi

CMD sh -c "spawn-fcgi -s /var/run/fcgiwrap.socket -M 666 /usr/bin/fcgiwrap && nginx -g 'daemon off;'"

