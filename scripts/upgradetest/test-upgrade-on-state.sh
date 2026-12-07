#!/usr/bin/env bash
# Tests a network upgrade against the current state of a live network:
# restores the state with the binary the network runs (fetch-state.sh), then
# applies the upgrade with the current code and runs its checks
# (TestNetworkUpgradeOnState of the upgrade, under evmd/upgrades/).
#
# Usage: scripts/upgradetest/test-upgrade-on-state.sh <network> [upgrade]
#
#   network   mainnet or testnet
#   upgrade   network upgrade to apply; defaults to the latest one
#
# Environment: UPGRADE_FROM (default: from the network registry) or
# UPGRADE_FROM_BINARY (see fetch-state.sh), and
# UPGRADETEST_WORK_DIR (default: build/upgradetest/<network>). An existing state
# in the work directory is reused unless REFRESH_STATE=1.
set -euo pipefail

NETWORK=${1:?network (mainnet|testnet)}
UPGRADE=${2:-}
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
WORK=${UPGRADETEST_WORK_DIR:-$ROOT/build/upgradetest/$NETWORK}

if [[ "${REFRESH_STATE:-0}" == 1 || ! -f "$WORK/state.json" ]]; then
	"$ROOT/scripts/upgradetest/fetch-state.sh" "$NETWORK" "$WORK" >/dev/null
fi

cd "$ROOT/evmd"
UPGRADE=${UPGRADE:-$(go run ./upgrades/upgradetest/cmd/networkupgrades | tail -n 1)}
[[ -n "$UPGRADE" ]] || { echo "test-upgrade-on-state: no network upgrade defined" >&2; exit 1; }
UPGRADETEST_STATE_DIR=$WORK/home UPGRADETEST_UPGRADE=$UPGRADE \
	go test -count=1 -run '^TestNetworkUpgradeOnState$' -v ./upgrades/...
