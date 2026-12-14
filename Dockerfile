FROM cimg/go:1.27.5

ENV GOCACHE=/tmp/gocache \
    GOPATH=/tmp/go

WORKDIR /app/test
ENTRYPOINT ["make", "test"]
