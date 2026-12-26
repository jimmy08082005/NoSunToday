FROM golang:tip-alpine

RUN apk upgrade --no-cache \
    && apk add --no-cache make \
    && adduser -D testuser

ENV HOME=/tmp

USER testuser
WORKDIR /app/test

ENTRYPOINT ["make", "test"]
