# The release tarball for both architectures (Microsoft's apt repo has no
# arm64 build for Ubuntu), checked against the release's hashes.sha256, which
# is UTF-16 with a byte-order mark.
# POWERSHELL_VERSION=latest tracks the newest stable release; or pin e.g. 7.5.4.
ARG POWERSHELL_VERSION=latest
RUN apt-get update \
    && apt-get install -y --no-install-recommends libicu74 libssl3t64 zlib1g libgssapi-krb5-2 less \
    && rm -rf /var/lib/apt/lists/*
RUN set -eu; \
    case "$TARGETARCH" in amd64) arch=x64 ;; arm64) arch=arm64 ;; *) echo "unsupported architecture: $TARGETARCH" >&2; exit 1 ;; esac; \
    tag="v${POWERSHELL_VERSION#v}"; \
    [ "$POWERSHELL_VERSION" != latest ] || tag=$(/usr/local/lib/aide/github-latest-tag.sh PowerShell/PowerShell); \
    ver="${tag#v}"; file="powershell-${ver}-linux-${arch}.tar.gz"; \
    base="https://github.com/PowerShell/PowerShell/releases/download/$tag"; \
    tmp=$(mktemp -d); \
    curl -fsSL -o "$tmp/$file" "$base/$file"; \
    curl -fsSL -o "$tmp/hashes.sha256" "$base/hashes.sha256"; \
    bom=$(head -c 2 "$tmp/hashes.sha256" | od -An -tx1 | tr -d ' \n'); \
    if [ "$bom" = fffe ]; then iconv -f UTF-16LE -t UTF-8 "$tmp/hashes.sha256"; else cat "$tmp/hashes.sha256"; fi > "$tmp/hashes.txt"; \
    sum=$(tr -d '\r' < "$tmp/hashes.txt" | sed '1s/^\xef\xbb\xbf//' | awk -v f="$file" '{ n=$2; sub(/^\*/, "", n) } n == f { print $1; exit }'); \
    [ -n "$sum" ] || { echo "no hash for $file in hashes.sha256" >&2; exit 1; }; \
    echo "$sum  $tmp/$file" | sha256sum -c -; \
    rm -rf /opt/microsoft/powershell/7; mkdir -p /opt/microsoft/powershell/7; \
    tar -xzf "$tmp/$file" -C /opt/microsoft/powershell/7 --no-same-owner; \
    chmod 0755 /opt/microsoft/powershell/7/pwsh; \
    ln -sf /opt/microsoft/powershell/7/pwsh /usr/local/bin/pwsh; \
    rm -rf "$tmp"
# No telemetry, no update nag on every start.
ENV POWERSHELL_TELEMETRY_OPTOUT=1 POWERSHELL_UPDATECHECK=Off
RUN pwsh -NoLogo -NoProfile -Command '$PSVersionTable.PSVersion.ToString()'
