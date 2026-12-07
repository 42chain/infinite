#!/usr/bin/env bash
# Tests a network upgrade end to end with real binaries (tests/systemtests,
# TestNetworkUpgrade): a local multi-validator devnet runs the binary of
# UPGRADE_FROM, governance approves the upgrade, the chain halts, the nodes
# restart with the binary of the current code and keep processing Cosmos and
# EVM transactions.
#
# Usage: scripts/upgradetest/test-upgrade-system.sh [upgrade]
#
#   upgrade   network upgrade to apply; defaults to the latest one
#
# Environment: UPGRADE_FROM, the release tag the devnet starts from (default:
# the release the main network runs, from the network registry), or
# UPGRADE_FROM_BINARY (see build-binary.sh); UPGRADETEST_WORK_DIR (default:
# build/upgradetest/system).
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
WORK=${UPGRADETEST_WORK_DIR:-$ROOT/build/upgradetest/system}
SYSTEMTESTS=$ROOT/tests/systemtests

# The devnet network profile (evmd/networks).
CHAIN_ID=infinite_421018999-1
EVM_CHAIN_ID=421018999

if [[ -z "${UPGRADE_FROM_BINARY:-}" && -z "${UPGRADE_FROM:-}" ]]; then
	MAIN_NETWORK=$(python3 "$ROOT/scripts/ci/registry.py" networks | head -n 1)
	UPGRADE_FROM=$(python3 "$ROOT/scripts/ci/registry.py" release "$MAIN_NETWORK")
fi
FROM_BINARY=$("$ROOT/scripts/upgradetest/build-binary.sh" "${UPGRADE_FROM:-binary}" "$WORK/bin")

# Binaries up to v0.3.1 print duplicate protobuf registration warnings on every
# command, which corrupt the CLI output the test parses. Run them through a
# wrapper that drops those lines; exec keeps the node's PID for signals.
mkdir -p "$WORK/bin"
FROM_WRAPPER=$WORK/bin/$(basename "$FROM_BINARY")-filtered
cat >"$FROM_WRAPPER" <<EOF
#!/usr/bin/env bash
filter() { grep --line-buffered -v -E 'proto: duplicate proto type registered|^error with code store:[0-9]+ is already registered'; }
exec "$FROM_BINARY" "\$@" > >(filter) 2> >(filter >&2)
EOF
chmod +x "$FROM_WRAPPER"

UPGRADE=${1:-$(cd "$ROOT/evmd" && go run ./upgrades/upgradetest/cmd/networkupgrades | tail -n 1)}
[[ -n "$UPGRADE" ]] || { echo "test-upgrade-system: no network upgrade defined" >&2; exit 1; }

mkdir -p "$SYSTEMTESTS/binaries"
make -C "$ROOT" build-infinited BUILDDIR="$SYSTEMTESTS/binaries" >&2

echo "test-upgrade-system: $UPGRADE from $FROM_BINARY on $CHAIN_ID" >&2
cd "$SYSTEMTESTS"
UPGRADE_FROM_BINARY=$FROM_WRAPPER UPGRADE_NAME=$UPGRADE UPGRADE_EVM_CHAIN_ID=$EVM_CHAIN_ID \
	go test -tags=system_test -timeout=30m -count=1 -v -run '^TestNetworkUpgrade$' . \
	--binary infinited --chain-id "$CHAIN_ID" --bech32 infinite --nodes-count 4 --wait-time 60s
