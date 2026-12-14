FROM alpine:latest

ARG GO_VERSION=1.27.5

RUN apk add --no-cache make curl ca-certificates \
    && curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" | tar -C /usr/local -xz \
    && apk del curl

ENV PATH="/usr/local/go/bin:${PATH}" \
    CGO_ENABLED=0 \
    GOCACHE=/tmp/gocache \
    GOPATH=/tmp/go

RUN adduser -D -u 1001 testuser
USER testuser
WORKDIR /app/test

ENTRYPOINT ["make", "test"]
