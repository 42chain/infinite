# Shared settings of the checks (scripts/ci/checks/*.sh). Sourced, not run.
#
# Environment, for slower machines:
#   CI_TEST_TIMEOUT       timeout of each Go test binary (default 15m, as upstream)
#   CI_TEST_PARALLEL      Go test packages run at once (go test -p; default: one per CPU)
#   CI_SYSTEM_WAIT_TIME   how long system tests wait for blocks and transactions
#                         (default 20s, as upstream)
#   CI_SYSTEM_TIMEOUT     timeout of all the system tests (default 30m, as upstream)
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
CI_TEST_TIMEOUT=${CI_TEST_TIMEOUT:-15m}
CI_TEST_PARALLEL=${CI_TEST_PARALLEL:-}
CI_SYSTEM_WAIT_TIME=${CI_SYSTEM_WAIT_TIME:-20s}
CI_WORK=$ROOT/build/ci
mkdir -p "$CI_WORK"

# Temporary files of each check, emptied when it starts. The tests leave
# directories behind (evmd creates an evmd-temp-homedir for every application
# it builds, and a killed test keeps its own), and /tmp is often held in memory
# (tmpfs), where they accumulate and take memory from later runs.
export TMPDIR=$CI_WORK/tmp/$(basename "$0" .sh)
rm -rf "$TMPDIR" && mkdir -p "$TMPDIR"

log() { echo "[$(basename "$0" .sh)] $*" >&2; }

# require <tool>...: exits with status 3 when a tool is missing, so that the
# check is reported as not run rather than as failed.
require() {
	local missing=()
	for tool; do command -v "$tool" >/dev/null 2>&1 || missing+=("$tool"); done
	if ((${#missing[@]})); then
		log "missing tools: ${missing[*]}"
		exit 3
	fi
}

require_python_yaml() {
	require python3
	python3 -c 'import yaml' 2>/dev/null || { log "missing tool: PyYAML (pip install pyyaml)"; exit 3; }
}

# Extra go test flags from the environment.
go_test_flags() {
	echo "-timeout=$CI_TEST_TIMEOUT${CI_TEST_PARALLEL:+ -p $CI_TEST_PARALLEL}"
}

# isolated_home: runs the rest of the check with HOME in a scratch directory.
# Upstream scripts of some checks delete and recreate node homes under $HOME
# (~/.evmd); this keeps them away from the user's files while Go, Foundry and
# Node keep their caches.
isolated_home() {
	export GOPATH=${GOPATH:-$(go env GOPATH)}
	export GOMODCACHE=${GOMODCACHE:-$(go env GOMODCACHE)}
	export GOCACHE=${GOCACHE:-$(go env GOCACHE)}
	export PATH=$GOPATH/bin:$PATH
	local home=$CI_WORK/home/$(basename "$0" .sh)
	rm -rf "$home" && mkdir -p "$home"
	export HOME=$home
	log "HOME=$HOME"
}

submodules() {
	git -C "$ROOT" submodule update --init --recursive "$@" >&2
}
