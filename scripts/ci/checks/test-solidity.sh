#!/usr/bin/env bash
# Upstream Solidity tests against an evmd node (make test-solidity).
source "$(dirname "$0")/../lib.sh"
require go make node yarn
isolated_home
make -C "$ROOT" test-solidity
