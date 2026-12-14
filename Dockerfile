FROM debian:latest

SHELL ["/bin/bash", "-eo", "pipefail", "-c"]

ARG GO_VERSION=1.27.5

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl make \
    && curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" | tar -xz -C /usr/local \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --uid 1000 --create-home tester

ENV PATH=/usr/local/go/bin:$PATH \
    GOCACHE=/tmp/gocache \
    GOPATH=/tmp/go

WORKDIR /app/test
USER tester
ENTRYPOINT ["make", "test"]
