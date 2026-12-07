#!/usr/bin/env bash
# Tests of the code of this chain, with the race detector: the infinited command,
# the network profiles, the network upgrades and the community pool. The tests on
# the state of a live network are skipped here (see upgrade-state.sh).
source "$(dirname "$0")/../lib.sh"
require go
cd "$ROOT/evmd"
# shellcheck disable=SC2046
go test -count=1 -race -tags=test -mod=readonly $(go_test_flags) \
	./cmd/infinited/... \
	./networks/... \
	./upgrades/... \
	./tests/communitypool/... \
	./tests/integration/precompiles/distribution/...
