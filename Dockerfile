FROM golang:1.27.5-alpine

RUN apk add --no-cache make

ENV CGO_ENABLED=0 \
    GOPATH=/home/testuser/go \
    GOMODCACHE=/home/testuser/go/pkg/mod \
    GOCACHE=/tmp/gocache \
    HOME=/tmp

RUN adduser -D -u 1001 testuser \
    && mkdir -p /app/test /home/testuser/go/pkg/mod /tmp/gocache /tmp/deps \
    && chown -R testuser:testuser /home/testuser /tmp/gocache /tmp/deps

USER testuser

WORKDIR /app/test

ENTRYPOINT ["make", "test"]
