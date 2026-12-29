# The release zip, checked against the release's checksums.txt.
# TFLINT_VERSION=latest tracks the newest release; or pin e.g. 0.59.1.
ARG TFLINT_VERSION=latest
RUN set -eu; \
    case "$TARGETARCH" in amd64|arm64) ;; *) echo "unsupported architecture: $TARGETARCH" >&2; exit 1 ;; esac; \
    tag="v${TFLINT_VERSION#v}"; \
    [ "$TFLINT_VERSION" != latest ] || tag=$(/usr/local/lib/aide/github-latest-tag.sh terraform-linters/tflint); \
    file="tflint_linux_${TARGETARCH}.zip"; \
    base="https://github.com/terraform-linters/tflint/releases/download/$tag"; \
    tmp=$(mktemp -d); \
    curl -fsSL -o "$tmp/$file" "$base/$file"; \
    curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt"; \
    (cd "$tmp" && grep -E "  $file\$" checksums.txt | sha256sum -c -); \
    unzip -q "$tmp/$file" tflint -d "$tmp"; \
    install -m 0755 "$tmp/tflint" /usr/local/bin/tflint; \
    rm -rf "$tmp"
# `tflint --init` downloads rule plugins from GitHub releases into this dir.
ENV TFLINT_PLUGIN_DIR=/var/cache/aide/tflint
RUN tflint --version
