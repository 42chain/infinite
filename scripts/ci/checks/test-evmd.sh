#!/usr/bin/env bash
# Upstream tests of the evmd module, which holds the application, with the race
# detector (make test-evmd). Includes the tests of test-infinite.
source "$(dirname "$0")/../lib.sh"
require go make
make -C "$ROOT" test-evmd ARGS="$(go_test_flags)"
