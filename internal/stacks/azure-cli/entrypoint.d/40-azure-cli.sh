#!/bin/bash
# The credentials volume starts empty; az needs its config dir to exist and be agent-owned.
set -eu
# shellcheck source=/dev/null
. /etc/aide/lib.sh
as_agent mkdir -p "$AIDE_CREDS/azure"
