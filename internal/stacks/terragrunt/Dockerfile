# The release binary, checked against the release's SHA256SUMS.
# TERRAGRUNT_VERSION=latest tracks the newest release; or pin e.g. 0.93.0.
ARG TERRAGRUNT_VERSION=latest
RUN set -eu; \
    case "$TARGETARCH" in amd64|arm64) ;; *) echo "unsupported architecture: $TARGETARCH" >&2; exit 1 ;; esac; \
    tag="v${TERRAGRUNT_VERSION#v}"; \
    [ "$TERRAGRUNT_VERSION" != latest ] || tag=$(/usr/local/lib/aide/github-latest-tag.sh gruntwork-io/terragrunt); \
    file="terragrunt_linux_${TARGETARCH}"; \
    base="https://github.com/gruntwork-io/terragrunt/releases/download/$tag"; \
    tmp=$(mktemp -d); \
    curl -fsSL -o "$tmp/$file" "$base/$file"; \
    curl -fsSL -o "$tmp/SHA256SUMS" "$base/SHA256SUMS"; \
    (cd "$tmp" && grep -E "  $file\$" SHA256SUMS | sha256sum -c -); \
    install -m 0755 "$tmp/$file" /usr/local/bin/terragrunt; \
    rm -rf "$tmp"
# Downloaded modules and the shared provider cache go to the cache volume, out
# of the workspace and out of the snapshot.
ENV TG_DOWNLOAD_DIR=/var/cache/aide/terragrunt/download \
    TG_PROVIDER_CACHE_DIR=/var/cache/aide/terragrunt/providers
RUN terragrunt --version
