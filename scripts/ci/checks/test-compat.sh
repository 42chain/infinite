#!/usr/bin/env bash
# Upstream compatibility tests of Ethereum tools against an evmd node
# (scripts/tests_compatibility_*.sh).
#
# Usage: checks/test-compat.sh [tool...]   tools: foundry foundry_uniswap_v3 hardhat viem web3js
source "$(dirname "$0")/../lib.sh"
require go make forge node npm jq curl git
TOOLS=("$@")
((${#TOOLS[@]})) || TOOLS=(foundry foundry_uniswap_v3 hardhat viem web3js)
submodules tests/evm-tools-compatibility
isolated_home
make -C "$ROOT" install
export COMPAT_DIR=$ROOT/tests/evm-tools-compatibility

# Upstream's cleanup_node stops local_node.sh, not the evmd node it started,
# which keeps running with the ports of the next tool's node: upstream runs each
# tool in a job of its own. Here the node is stopped after every tool.
NODE="evmd start .*--home $HOME/.evmd"
stop_node() {
	pkill -f "$NODE" 2>/dev/null || true
	for _ in $(seq 30); do
		pgrep -f "$NODE" >/dev/null || return 0
		sleep 1
	done
	pkill -9 -f "$NODE" 2>/dev/null || true
}
trap stop_node EXIT
for tool in "${TOOLS[@]}"; do
	log "$tool"
	"$ROOT/scripts/tests_compatibility_$tool.sh" --verbose
	stop_node
done
