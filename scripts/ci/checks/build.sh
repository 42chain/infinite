#!/usr/bin/env bash
# Builds evmd (make build) and infinited (make build-infinited) into build/.
source "$(dirname "$0")/../lib.sh"
require go make
make -C "$ROOT" build
make -C "$ROOT" build-infinited
"$ROOT/build/infinited" version --long | head -n 5
