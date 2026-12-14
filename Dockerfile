FROM golang:1.27.5

RUN useradd --create-home --uid 1000 tester

ENV GOCACHE=/tmp/gocache

WORKDIR /app/test
USER tester
ENTRYPOINT ["make", "test"]
