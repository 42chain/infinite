#!/usr/bin/env bash
# The network upgrade of the current code, end to end on a local network of four
# validators that starts with the release the main network runs
# (scripts/upgradetest/test-upgrade-system.sh).
source "$(dirname "$0")/../lib.sh"
require go git
[[ -n "${UPGRADE_FROM:-}${UPGRADE_FROM_BINARY:-}" ]] || require_python_yaml
"$ROOT/scripts/upgradetest/test-upgrade-system.sh" "$@"
