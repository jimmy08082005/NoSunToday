FROM golang:1.27.5-alpine

RUN apk add --no-cache make \
    && adduser -D -u 1000 tester

ENV GOCACHE=/tmp/gocache

WORKDIR /app/test
USER tester
ENTRYPOINT ["make", "test"]
