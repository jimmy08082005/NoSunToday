FROM openeuler/go:latest

RUN dnf -y upgrade \
    && dnf -y install --setopt=install_weak_deps=False make \
    && dnf clean all \
    && rm -rf /var/cache/dnf

ENV HOME=/tmp

USER 10000:10000
WORKDIR /app/test

ENTRYPOINT ["make", "test"]
