#!/usr/bin/env bash
# Upstream JSON-RPC compatibility tests against geth, in containers
# (make test-rpc-compat). As upstream's workflow, it fails when any test is
# reported Failed; Not Implemented, Legacy and Skipped are accepted.
#
# CI_RPC_COMPAT_TIMEOUT (default 30m, where timeout(1) exists) bounds the run:
# when a container stops before it is healthy, docker compose keeps waiting for
# the services that depend on it instead of exiting.
source "$(dirname "$0")/../lib.sh"
require make docker
OUT=$CI_WORK/rpc-compat.log
# The evmd container writes its node home, tests/jsonrpc/.evmd, as root: it is
# removed from a container, or the next checkout of a runner cannot clean it.
cleanup() {
	make -C "$ROOT" test-rpc-compat-stop >/dev/null 2>&1 || true
	docker run --rm -v "$ROOT/tests/jsonrpc:/jsonrpc" alpine rm -rf /jsonrpc/.evmd >/dev/null 2>&1 || true
}
trap cleanup EXIT
LIMIT=()
command -v timeout >/dev/null && LIMIT=(timeout --foreground "${CI_RPC_COMPAT_TIMEOUT:-30m}")
${LIMIT[@]+"${LIMIT[@]}"} make -C "$ROOT" test-rpc-compat 2>&1 | tee "$OUT" || true
FAILED=$(grep -o "Failed:.*[0-9]" "$OUT" | grep -o "[0-9]\+" | head -1 || true)
if [[ -z "$FAILED" ]]; then
	log "no result summary in the output"
	exit 1
fi
log "failed tests: $FAILED"
((FAILED == 0))
