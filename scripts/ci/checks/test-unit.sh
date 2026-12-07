#!/usr/bin/env bash
# Upstream unit tests of the root module, with the race detector (make test-unit).
source "$(dirname "$0")/../lib.sh"
require go make
make -C "$ROOT" test-unit ARGS="$(go_test_flags)"
