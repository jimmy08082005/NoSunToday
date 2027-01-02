FROM golang:alpine

RUN apk upgrade --no-cache \
    && apk add --no-cache make \
    && adduser -D testuser

ENV GOCACHE=/tmp/go-build

USER testuser

WORKDIR /app/test

ENTRYPOINT ["make", "test"]