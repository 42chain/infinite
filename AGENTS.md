# AGENTS.md

Guidance for AI coding agents working in this repository.

## Project Overview

This repository holds Infinite Drive, the protocol of the 42 Chain networks. It
is built on [Cosmos EVM](https://github.com/cosmos/evm), which adds an EVM to a
Cosmos SDK chain: Ethereum JSON-RPC, Solidity contracts, and Cosmos modules
(staking, bank, distribution, governance, IBC) exposed as precompiles.

Most of the tree is upstream Cosmos EVM, kept close to an upstream release so
that new releases can be merged. This chain's own code is small and lives in
known places (see [This chain's code](#this-chains-code)).

The node binary is `infinited`. `evmd`, upstream's example chain, is the
application it is built on, and stays buildable for upstream's tests.

## Repository Layout

Two Go modules:

- `./`: `github.com/cosmos/evm`, upstream's library (modules, precompiles,
  RPC). Its module path is upstream's and is not renamed.
- `./evmd/`: `github.com/cosmos/evm/evmd`, the application, the `evmd` and
  `infinited` commands, and the integration tests. It has its own
  `go.mod`/`go.sum` and its own Go version.

Upstream's top-level directories:

- `x/`: Cosmos SDK modules: `vm` (EVM), `erc20`, `feemarket`, `ibc`.
- `precompiles/`: Solidity-callable precompiles bridging into Cosmos modules.
- `ante/`: ante handlers for EVM and Cosmos transactions.
- `mempool/`: EVM-aware mempool.
- `rpc/`: Ethereum JSON-RPC server. `indexer/`: block/tx indexer behind it.
- `ethereum/`, `crypto/`, `encoding/`, `server/`, `client/`: supporting
  packages.
- `testutil/`: shared test helpers (network harness, factories, keyring).
- `tests/`: `integration/`, `jsonrpc/`, `solidity/`, `systemtests/`,
  `evm-tools-compatibility/`, `speedtest/`.
- `proto/`: protobuf definitions; generated code lives next to the modules.
- `contracts/`: Solidity sources compiled via `scripts/compile_smart_contracts`.
- `docs/migrations/`: upstream's upgrade guides between its releases.

## This chain's code

- `evmd/cmd/infinited/`: the `infinited` command: the evmd application with
  the networks' identity and defaults.
- `evmd/networks/`: network profiles (chain IDs, denominations, precompiles,
  genesis parameters) for the live networks and local devnets.
- `evmd/upgrades/`: network upgrades, one package per upgrade plan
  (`v<cosmos/evm version>-<N>`, e.g. `v0_7_5_1`), registered in
  `evmd/network_upgrades.go`. `evmd/upgrades/upgradetest/` checks an upgrade
  against a real network state.
- `evmd/app.go`: upstream's application, with this chain's wiring added
  (`x/protocolpool` holds the community pool).
- `evmd/tests/communitypool/`: tests of the community pool.
- `scripts/devnet/`: a local devnet node for development (`start-node.sh`).
- `scripts/ci/`: the integrity checks, run the same way locally and in
  GitHub Actions (`scripts/ci/README.md`).
- `scripts/upgradetest/`: network upgrade tests on a local devnet and on the
  live networks' state.
- `.github/workflows/infinite-*.yml`: this chain's workflows. Upstream's
  workflow files stay unchanged.

## Toolchain

- Go: the version of each module's `go.mod`; `evmd/` requires a newer Go than
  the root module.
- CGO required for builds (`CGO_ENABLED=1`).
- `golangci-lint`: the version pinned in the Makefile.
- Docker for protobuf generation, localnet and the JSON-RPC compatibility test.
- Foundry (`forge`), Node.js and yarn for the system, Solidity and
  compatibility tests.
- Python 3 with PyYAML for the upgrade tests.

## Common Commands

Run from the repo root unless noted.

```bash
make build-infinited        # infinited, into ./build/infinited
make install-infinited      # infinited, into $GOPATH/bin
make build                  # upstream's evmd, into ./build/evmd
make start-devnet-node      # a local devnet node, JSON-RPC on 127.0.0.1:8545

scripts/ci/run.sh doctor    # tools of this machine and the checks it can run
scripts/ci/run.sh list      # checks and groups
scripts/ci/run.sh quick     # build, lint, this chain's tests
scripts/ci/run.sh <check>   # e.g. test-infinite, test-evmd, upgrade-system
```

All Go tests use the `test` build tag (`-tags=test`). Tests under `evmd/` run
from that directory, because it is a separate module:

```bash
cd evmd && go test -tags=test ./cmd/infinited/... ./networks/... ./upgrades/... ./tests/communitypool/...
```

Lint, format, protobuf and mocks use upstream's targets: `make lint`,
`make format`, `make proto-gen`, `make mocks`.

## Conventions

- **Keep upstream code as upstream has it.** Change it only when this chain
  needs it, in the smallest way, and say why in the commit. Prefer adding code
  in this chain's own packages to editing upstream's. Unchanged upstream code
  merges cleanly from new upstream releases.
- **Do not rename upstream.** Module paths, package names and the `evmd`
  application stay as upstream has them.
- **Two modules, one repo.** When changing types of the root module that
  `evmd` uses, run the tests of both modules. `go.work` is not used.
- **Build tag `test`.** Test-only helpers live behind `//go:build test`;
  without the tag, tests fail with "undefined" errors.
- **No generated edits.** Do not hand-edit `*.pb.go`, `*.pb.gw.go` or
  `*.pulsar.go`; regenerate with `make proto-gen`.
- **State changes need a network upgrade.** A change to chain state, module
  parameters, store layout or consensus behavior goes in the network upgrade
  of the next release (`evmd/upgrades/`), with its checks in `upgradetest`.
- **Precompile changes** update both the Go bindings and the Solidity ABI in
  `precompiles/*/abi.json`.
- **Commits** use [conventional commit](https://www.conventionalcommits.org/)
  messages (`feat:`, `fix:`, `test:`, `ci:`, `docs:`, `chore:`). See
  `CONTRIBUTING.md`.
- **Names of this chain's scripts and targets.**
  - Scripts live in `scripts/<area>/`, one lowercase, one-word directory per
    area (`ci`, `upgradetest`, `devnet`); never at the root or loose in
    `scripts/`, which hold upstream's.
  - Script names are kebab-case and start with a verb: `<verb>-<object>.sh`
    (`build-binary.sh`, `start-node.sh`). Fixed exceptions: `run.sh` (an
    area's entry point), `lib.sh` (shared functions, never run alone) and the
    checks, named after the check.
  - Python files are snake_case (PEP 8); Go packages and commands are
    lowercase without separators (`networkupgrades`). A scripts directory tied
    to a Go package takes its name (`upgradetest`).
  - Make targets are kebab-case, start with a verb and never redefine
    upstream's: `build-infinited`, `start-devnet-node`.
  - Environment variables are upper snake case with the area as prefix
    (`CI_TEST_TIMEOUT`, `UPGRADE_FROM`, `DEVNET_HOME`).
  - Every script starts with a comment saying what it does, its usage and its
    environment, and runs with `set -euo pipefail`.
- **Do only what the task asks.** Do not refactor adjacent code or add unused
  abstractions.

## Where to Look First

- Network parameters and identity: `evmd/networks/profiles.go`.
- An upgrade's store changes and migrations: `evmd/upgrades/<plan>/`.
- Application wiring: `evmd/app.go`.
- EVM keeper and state transitions: `x/vm/keeper/`.
- JSON-RPC namespaces: `rpc/namespaces/ethereum/`.
- Integration test patterns: `evmd/tests/integration/` and
  `testutil/integration/evm/network/`.

## Things to Avoid

- Hand-editing `go.sum`, coverage files, or generated and vendored files.
- Skipping git hooks (`--no-verify`).
- Touching git submodules (`tests/**/lib/*`, `forge-std`).
- Committing keys, mnemonics or node homes; tests create their own.
