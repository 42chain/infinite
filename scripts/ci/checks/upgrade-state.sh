#!/usr/bin/env bash
# The network upgrade of the current code on the current state of a live
# network, restored by state sync (scripts/upgradetest/test-upgrade-on-state.sh).
# Needs internet access. The state is fetched again unless REUSE_STATE=1.
#
# Usage: checks/upgrade-state.sh <network>
source "$(dirname "$0")/../lib.sh"
NETWORK=${1:?network (mainnet|testnet)}
require go git curl
require_python_yaml
[[ "${REUSE_STATE:-0}" == 1 ]] || export REFRESH_STATE=1
"$ROOT/scripts/upgradetest/test-upgrade-on-state.sh" "$NETWORK"
