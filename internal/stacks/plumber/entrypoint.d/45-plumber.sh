#!/bin/bash
# The credentials volume starts empty; create PLUMBER_CONFIG_DIR and
# PLUMBER_STATE_DIR there, agent-owned and private (plumber keeps its daemon
# token and run store in them).
set -eu
# shellcheck source=/dev/null
. /etc/aide/lib.sh
as_agent mkdir -p -m 0700 "$AIDE_CREDS/plumber" "$AIDE_CREDS/plumber/config" "$AIDE_CREDS/plumber/data"
