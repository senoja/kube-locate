FROM debian:stable-slim
ARG BLOOD_VERSION
RUN dpkg --add-architecture amd64 && dpkg --add-architecture arm64 && apt-get update -qq \
 && apt-get install -y -qq --no-install-recommends ca-certificates curl clang lld musl-dev:amd64 musl-dev:arm64 >/dev/null
RUN set -eu; case "$(uname -m)" in x86_64) host=linux-x86_64 ;; aarch64) host=linux-arm64 ;; esac; \
    base=https://github.com/anomalyco/blood/releases/download/v$BLOOD_VERSION; archive=blood-$BLOOD_VERSION-$host.tar.gz; \
    cd /tmp; curl -fsSLO "$base/$archive"; curl -fsSLO "$base/SHA256SUMS.txt"; \
    grep "  $archive\$" SHA256SUMS.txt | sha256sum -c -; mkdir /opt/blood; tar -xzf "$archive" -C /opt/blood; rm "$archive"
ENV PATH=/opt/blood:$PATH
WORKDIR /src
