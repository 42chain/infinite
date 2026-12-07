#!/usr/bin/env bash
# golangci-lint with upstream's version and configuration: over the root module
# (upstream target make lint-go), and over the packages of evmd/ that hold this
# chain's code. evmd/ is a nested module that upstream does not lint, and its
# upstream code does not pass the linter, so it is not linted as a whole.
source "$(dirname "$0")/../lib.sh"
require go make
# make lint-go installs golangci-lint into GOPATH/bin and runs it from PATH.
export PATH=$(go env GOPATH)/bin:$PATH
make -C "$ROOT" lint-go
log "evmd: this chain's packages"
cd "$ROOT/evmd"
golangci-lint run --timeout=15m --config "$ROOT/.golangci.yml" \
	./cmd/infinited/... \
	./networks/... \
	./upgrades/... \
	./tests/communitypool/... \
	./tests/integration/precompiles/distribution/...
