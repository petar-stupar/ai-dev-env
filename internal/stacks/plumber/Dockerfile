# plumber ships as an npm tarball on its GitHub release (not on npm yet), with
# a .sha256 beside it. PLUMBER_VERSION=latest takes the newest release,
# prereleases included: every plumber release is an alpha for now.
ARG PLUMBER_REPO=nqode-io/plumber
ARG PLUMBER_VERSION=latest
# The ACP adapter plumber's Claude Code worker drives; the version plumber is tested with.
ARG CLAUDE_AGENT_ACP_VERSION=0.75.1

# While the repository is private the download needs a token. aide passes one
# as the optional build secret github_token (from GITHUB_TOKEN, GH_TOKEN or
# `gh auth token` on the host); it reaches curl on stdin, never argv, a layer
# or the image. Without one the download is anonymous, which is all a public
# repository needs.
RUN --mount=type=secret,id=github_token,env=GITHUB_TOKEN,required=false set -eu; \
    gh_curl() { \
        if [ -n "${GITHUB_TOKEN:-}" ]; then \
            printf 'header = "Authorization: Bearer %s"\n' "$GITHUB_TOKEN" | curl -fsSL -K - "$@"; \
        else \
            curl -fsSL "$@"; \
        fi; \
    }; \
    tmp=$(mktemp -d); \
    api="https://api.github.com/repos/$PLUMBER_REPO"; \
    if [ "$PLUMBER_VERSION" = latest ]; then rel_url="$api/releases?per_page=1"; sel='.[0]'; \
    else rel_url="$api/releases/tags/v${PLUMBER_VERSION#v}"; sel='.'; fi; \
    code=$(gh_curl -H 'Accept: application/vnd.github+json' -o "$tmp/release.json" -w '%{http_code}' "$rel_url") || true; \
    case "$code" in \
        200) ;; \
        401) echo "GitHub rejected the token for $PLUMBER_REPO (401): fix or unset GITHUB_TOKEN / GH_TOKEN on the host, or run 'gh auth login', then build again" >&2; exit 1 ;; \
        403|404) echo "cannot read the releases of $PLUMBER_REPO ($code): while it is private, build with a token that can read it (GITHUB_TOKEN, GH_TOKEN or 'gh auth login' on the host)" >&2; exit 1 ;; \
        *) echo "cannot read the releases of $PLUMBER_REPO (HTTP ${code:-error})" >&2; exit 1 ;; \
    esac; \
    rel=$(jq "$sel" "$tmp/release.json"); \
    tag=$(printf '%s' "$rel" | jq -r '.tag_name // empty'); \
    [ -n "$tag" ] || { echo "no release $PLUMBER_VERSION in $PLUMBER_REPO" >&2; exit 1; }; \
    file="nqode-io-plumber-${tag#v}.tgz"; \
    for f in "$file" "$file.sha256"; do \
        url=$(printf '%s' "$rel" | jq -r --arg n "$f" '.assets[] | select(.name == $n) | .url'); \
        [ -n "$url" ] || { echo "release $tag has no asset $f" >&2; exit 1; }; \
        gh_curl -H 'Accept: application/octet-stream' -o "$tmp/$f" "$url"; \
    done; \
    (cd "$tmp" && sha256sum -c "$file.sha256"); \
    npm24 install -g --no-fund --no-audit "$tmp/$file" "@agentclientprotocol/claude-agent-acp@${CLAUDE_AGENT_ACP_VERSION}"; \
    rm -rf "$tmp"; \
    chown -R agent:agent /opt/node/24; \
    for tool in plumber claude-agent-acp; do \
        printf '#!/bin/sh\nPATH=/opt/node/24/bin:$PATH exec /opt/node/24/bin/%s "$@"\n' "$tool" > "/usr/local/bin/$tool"; \
        chmod 0755 "/usr/local/bin/$tool"; \
    done
RUN plumber --version && claude-agent-acp --version

# The user policy (which repositories plumber trusts) and the run store must
# survive a rebuild, so both live on the credentials volume. plumber refuses a
# symlinked store, so it is pointed there with its own overrides instead.
ENV PLUMBER_CONFIG_DIR=/home/agent/.credentials/plumber/config \
    PLUMBER_STATE_DIR=/home/agent/.credentials/plumber/data
