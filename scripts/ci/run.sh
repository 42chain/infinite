#!/usr/bin/env bash
# Runs the integrity checks of the repository, one by one or in groups, with the
# same commands locally, on a self-hosted runner and in GitHub Actions
# (.github/workflows/infinite-*.yml). See scripts/ci/README.md.
#
# Usage:
#   scripts/ci/run.sh <check|group>...   run checks, in order; a summary at the end
#   scripts/ci/run.sh list               the checks and groups
#   scripts/ci/run.sh doctor             tools and resources of this machine
#   scripts/ci/run.sh expand <name>...   the checks that checks and groups stand for,
#                                        one per line (used by the workflows)
#
# Each check is scripts/ci/checks/<check>.sh and can also be run directly. Its
# output is shown and saved to build/ci/logs/<check>.log.
#
# Environment: CI_FAIL_FAST=1 stops at the first check that does not pass; see
# scripts/ci/lib.sh for the settings for slower machines.
set -uo pipefail

CI_DIR=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$CI_DIR/../.." && pwd)
LOGS=$ROOT/build/ci/logs

CHECKS="build lint test-infinite test-unit test-evmd test-system test-solidity test-compat test-rpc-compat upgrade-system upgrade-state-mainnet upgrade-state-testnet"

describe() {
	case $1 in
	build) echo "builds evmd and infinited" ;;
	lint) echo "golangci-lint: root module and this chain's packages in evmd/" ;;
	test-infinite) echo "tests of this chain's code (-race)" ;;
	test-unit) echo "upstream unit tests, root module (-race)" ;;
	test-evmd) echo "upstream tests of the evmd module (-race)" ;;
	test-system) echo "upstream system tests: local 4-validator networks" ;;
	test-solidity) echo "upstream Solidity tests against a node" ;;
	test-compat) echo "upstream compatibility tests: foundry, hardhat, viem, web3js" ;;
	test-rpc-compat) echo "upstream JSON-RPC compatibility tests against geth (Docker)" ;;
	upgrade-system) echo "network upgrade on a local network, from the release mainnet runs" ;;
	upgrade-state-*) echo "network upgrade on the live state of ${1#upgrade-state-} (internet)" ;;
	esac
}

tools_of() {
	case $1 in
	build | test-infinite) echo "go" ;;
	lint | test-unit | test-evmd) echo "go make" ;;
	test-system) echo "go make forge git" ;;
	test-solidity) echo "go make node yarn" ;;
	test-compat) echo "go make forge node npm jq curl git" ;;
	test-rpc-compat) echo "make docker" ;;
	upgrade-system) echo "go git python3+yaml" ;;
	upgrade-state-*) echo "go git curl python3+yaml" ;;
	esac
}

group() {
	case $1 in
	quick) echo "build lint test-infinite" ;;
	upstream) echo "test-unit test-evmd test-system test-solidity test-compat test-rpc-compat" ;;
	upgrade) echo "upgrade-system" ;;
	live) echo "upgrade-state-mainnet upgrade-state-testnet" ;;
	ci) echo "$(group quick) $(group upstream) $(group upgrade)" ;;
	all) echo "$(group ci) $(group live)" ;;
	esac
}
GROUPS_LIST="quick upstream upgrade live ci all"

list() {
	echo "Checks:"
	for c in $CHECKS; do printf '  %-24s %s\n' "$c" "$(describe "$c")"; done
	echo
	echo "Groups:"
	for g in $GROUPS_LIST; do printf '  %-10s %s\n' "$g" "$(group "$g")"; done
}

has_tool() {
	case $1 in
	python3+yaml) python3 -c 'import yaml' >/dev/null 2>&1 ;;
	*) command -v "$1" >/dev/null 2>&1 ;;
	esac
}

doctor() {
	local cpus mem_gb disk_gb
	if [[ $(uname) == Darwin ]]; then
		cpus=$(sysctl -n hw.ncpu)
		mem_gb=$(($(sysctl -n hw.memsize) / 1024 / 1024 / 1024))
	else
		cpus=$(nproc)
		mem_gb=$(($(awk '/MemTotal/ {print $2}' /proc/meminfo) / 1024 / 1024))
	fi
	disk_gb=$(($(df -Pk "$ROOT" | awk 'NR==2 {print $4}') / 1024 / 1024))
	echo "Machine: $cpus CPU, $mem_gb GB RAM, $disk_gb GB free disk"
	if ((cpus < 4 || mem_gb < 16)); then
		echo "  below 4 CPU / 16 GB: the upstream suites and system tests may time out;"
		echo "  run them one at a time and raise CI_TEST_TIMEOUT and CI_SYSTEM_WAIT_TIME (README)"
	fi
	if ((disk_gb < 40)); then
		echo "  below 40 GB free: the group ci needs room for the Go build cache (15+ GB"
		echo "  with -race), node data and Docker images (README: Disk space)"
	fi
	echo
	echo "Checks this machine can run:"
	local c t missing
	for c in $CHECKS; do
		missing=""
		for t in $(tools_of "$c"); do has_tool "$t" || missing="$missing $t"; done
		if [[ -z "$missing" ]]; then
			printf '  %-24s ready\n' "$c"
		else
			printf '  %-24s missing:%s\n' "$c" "$missing"
		fi
	done
}

expand() {
	local arg
	for arg; do
		if [[ " $GROUPS_LIST " == *" $arg "* ]]; then
			group "$arg"
		elif [[ " $CHECKS " == *" $arg "* ]]; then
			echo "$arg"
		else
			echo "run.sh: unknown check or group: $arg (see: scripts/ci/run.sh list)" >&2
			return 1
		fi
	done
}

run_check() {
	local check=$1
	case $check in
	upgrade-state-*) "$CI_DIR/checks/upgrade-state.sh" "${check#upgrade-state-}" ;;
	*) "$CI_DIR/checks/$check.sh" ;;
	esac
}

case ${1:-} in
"" | -h | --help) sed -n '2,17p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
list) list; exit 0 ;;
doctor) doctor; exit 0 ;;
expand)
	shift
	NAMES=$(expand "$@") || exit 2
	# shellcheck disable=SC2086
	printf '%s\n' $NAMES | awk '!seen[$0]++'
	exit 0
	;;
esac

SELECTED=$(expand "$@") || exit 2
mkdir -p "$LOGS"
SUMMARY=""
STATUS=0
for check in $SELECTED; do
	echo "==> $check: $(describe "$check")"
	start=$SECONDS
	run_check "$check" 2>&1 | tee "$LOGS/$check.log"
	code=${PIPESTATUS[0]}
	elapsed=$((SECONDS - start))
	case $code in
	0) result=PASS ;;
	3) result="NOT RUN (missing tools)" ;;
	*) result="FAIL (exit $code)" ;;
	esac
	echo "<== $check: $result in $((elapsed / 60))m$((elapsed % 60))s"
	SUMMARY="$SUMMARY$(printf '  %-24s %-26s %4dm%02ds' "$check" "$result" $((elapsed / 60)) $((elapsed % 60)))"$'\n'
	if ((code != 0)); then
		STATUS=1
		[[ "${CI_FAIL_FAST:-0}" == 1 ]] && break
	fi
done

echo
echo "Summary (logs in build/ci/logs/):"
printf '%s' "$SUMMARY"
exit $STATUS
