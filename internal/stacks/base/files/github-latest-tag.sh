#!/bin/sh
# github-latest-tag.sh OWNER/REPO: print the tag of the repository's latest
# (non-prerelease) release. It follows the github.com/…/releases/latest
# redirect instead of calling the API, so it is not rate limited.
set -eu
repo="${1:?usage: github-latest-tag.sh OWNER/REPO}"
case "$repo" in
    */*) ;;
    *) echo "github-latest-tag.sh: want OWNER/REPO, got $repo" >&2; exit 2 ;;
esac
url="$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$repo/releases/latest")"
tag="${url##*/tag/}"
[ -n "$tag" ] && [ "$tag" != "$url" ] || { echo "github-latest-tag.sh: no release found for $repo" >&2; exit 1; }
printf '%s\n' "$tag"
