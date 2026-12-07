#!/usr/bin/env bash
# Upstream system tests: local multi-validator networks of evmd (tests/systemtests).
# Skipped: TestChainUpgrade, an upgrade from upstream's v0.6.0 that this chain
# never ran, and TestNetworkUpgrade, run by upgrade-system.sh.
source "$(dirname "$0")/../lib.sh"
require go make forge git
submodules tests/systemtests/Counter/lib/forge-std
make -C "$ROOT" build
mkdir -p "$ROOT/tests/systemtests/binaries"
cp "$ROOT/build/evmd" "$ROOT/tests/systemtests/binaries/"
(cd "$ROOT/tests/systemtests/Counter" && forge build)
cd "$ROOT/tests/systemtests"
go test -failfast -count=1 -timeout="${CI_SYSTEM_TIMEOUT:-30m}" -mod=readonly -tags=system_test -v \
	-skip '^(TestChainUpgrade|TestNetworkUpgrade)$' ./... \
	--wait-time="$CI_SYSTEM_WAIT_TIME" --binary evmd --chain-id local-4221
