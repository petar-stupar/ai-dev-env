# The release tarball, checked against the release's checksums file.
# GITLEAKS_VERSION=latest tracks the newest release; or pin e.g. 8.28.0.
ARG GITLEAKS_VERSION=latest
RUN set -eu; \
    case "$TARGETARCH" in amd64) arch=x64 ;; arm64) arch=arm64 ;; *) echo "unsupported architecture: $TARGETARCH" >&2; exit 1 ;; esac; \
    tag="v${GITLEAKS_VERSION#v}"; \
    [ "$GITLEAKS_VERSION" != latest ] || tag=$(/usr/local/lib/aide/github-latest-tag.sh gitleaks/gitleaks); \
    ver="${tag#v}"; file="gitleaks_${ver}_linux_${arch}.tar.gz"; \
    base="https://github.com/gitleaks/gitleaks/releases/download/$tag"; \
    tmp=$(mktemp -d); \
    curl -fsSL -o "$tmp/$file" "$base/$file"; \
    curl -fsSL -o "$tmp/checksums.txt" "$base/gitleaks_${ver}_checksums.txt"; \
    (cd "$tmp" && grep -E "  $file\$" checksums.txt | sha256sum -c -); \
    tar -xzf "$tmp/$file" -C "$tmp" gitleaks; \
    install -m 0755 "$tmp/gitleaks" /usr/local/bin/gitleaks; \
    rm -rf "$tmp"
RUN gitleaks version
