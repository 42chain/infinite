# Integrity checks

Every check of this repository is one script, `scripts/ci/checks/<check>.sh`.
`scripts/ci/run.sh` runs them one by one or in groups. The same command runs
the check on a developer machine, on a self-hosted runner and in GitHub Actions
(`.github/workflows/infinite-*.yml`), so a result in one place can be
reproduced in the others.

The upstream suites run through upstream's own Makefile targets and scripts,
unchanged. The checks add only what this chain needs: its own tests, its
network upgrades, and settings for machines slower than upstream's.

## Running the checks

```bash
scripts/ci/run.sh doctor                  # tools and resources of this machine, and the checks it can run
scripts/ci/run.sh list                    # checks and groups
scripts/ci/run.sh test-infinite           # one check
scripts/ci/run.sh build lint test-system  # several, in order
scripts/ci/run.sh quick                   # a group
scripts/ci/run.sh ci                      # everything that does not need the live networks
scripts/ci/run.sh all                     # everything
scripts/ci/run.sh expand upgrade build    # the checks that names stand for, one per line
scripts/ci/checks/test-compat.sh viem     # a check script directly, with its own arguments
```

Each check's output is shown and saved to `build/ci/logs/<check>.log`. At the
end, `run.sh` prints a summary with the result and duration of each check, and
exits with status 1 if any check did not pass. A check whose tools are missing
is reported as `NOT RUN` and counts as not passed. With `CI_FAIL_FAST=1`,
`run.sh` stops at the first check that does not pass.

## Checks

| Check | What it verifies | Tools |
|---|---|---|
| `build` | `evmd` (`make build`) and `infinited` (`make build-infinited`) build; written to `build/` | go, make |
| `lint` | golangci-lint with upstream's version and configuration: the root module (`make lint-go`), and the packages of `evmd/` that hold this chain's code. `evmd/` is a nested module that upstream does not lint, and its upstream code does not pass the linter | go, make |
| `test-infinite` | Tests of this chain's code, with `-race`: `infinited` command, network profiles, network upgrades, community pool | go |
| `test-unit` | Upstream unit tests of the root module, with `-race` (`make test-unit`) | go, make |
| `test-evmd` | Upstream tests of the `evmd` module, the application, with `-race` (`make test-evmd`) | go, make |
| `test-system` | Upstream system tests: local networks of 4 validators (`tests/systemtests`). Skips `TestChainUpgrade`, upstream's upgrade from its v0.6.0, which this chain never ran | go, make, forge, git |
| `test-solidity` | Upstream Solidity tests against a node (`make test-solidity`) | go, make, node, yarn |
| `test-compat` | Upstream compatibility tests of foundry, foundry + Uniswap v3, hardhat, viem and web3js against a node | go, make, forge, node, npm, jq, curl, git |
| `test-rpc-compat` | Upstream JSON-RPC compatibility tests against geth, in containers (`make test-rpc-compat`). As upstream, fails when a test is `Failed` | make, docker |
| `upgrade-system` | The network upgrade of the current code on a local network of 4 validators. The network starts with the release the main network runs, approves the upgrade by governance, halts, restarts with the current code, and processes Cosmos and EVM transactions | go, git, python3 + PyYAML |
| `upgrade-state-mainnet`, `upgrade-state-testnet` | The network upgrade of the current code on the current state of the live network, restored by state sync. Runs the upgrade's checks on that state. Needs internet access | go, git, curl, python3 + PyYAML |

`test-coverage` is not a check: upstream's `make test-unit-cover` runs the same
tests as `test-unit` and `test-evmd`, once more, to publish coverage to
Codecov.

### Groups

| Group | Checks |
|---|---|
| `quick` | build, lint, test-infinite |
| `upstream` | test-unit, test-evmd, test-system, test-solidity, test-compat, test-rpc-compat |
| `upgrade` | upgrade-system |
| `live` | upgrade-state-mainnet, upgrade-state-testnet |
| `ci` | quick + upstream + upgrade |
| `all` | ci + live |

## Before running locally

- **One check at a time on a machine.** The system tests, the node of the
  Solidity and compatibility tests, and the state sync of `upgrade-state` use
  fixed local ports (26656, 26657, 8545, 36656, and others). Running two checks
  at once, or a local node at the same time, makes them fail.
- **Your node homes are not touched.** Upstream's Solidity and compatibility
  scripts delete and recreate node homes under `$HOME` (`~/.evmd`). Those
  checks run with `HOME` set to a directory under `build/ci/home/`, keeping
  the Go, Foundry and Node caches.
- **Disk space.** The group `ci` needs about 40 GB free. The Go build cache
  alone grows by more than 15 GB with the `-race` test binaries of `test-unit`
  and `test-evmd`. Add room for node data, Docker images and, for `all`, the
  state of the live networks in `build/upgradetest/`. `go clean -cache` empties
  the cache. To keep it elsewhere, for example on an external disk, set
  `GOCACHE`.
- **Memory.** With `-race`, one test package of `test-evmd` (the integration
  tests) uses about 10 GB, and others about 8 GB. `test-evmd` needs a machine
  with at least 16 GB, running one package at a time (`CI_TEST_PARALLEL=1`);
  more packages at once multiply the memory. The other checks fit in 8 GB.
- **Temporary files.** The checks keep them in `build/ci/tmp/`, emptied when
  each check starts, instead of `/tmp`, which is often held in memory: the
  tests leave a directory behind for every application they build.
- **Network data.** `upgrade-system` and `upgrade-state-*` read the networks'
  release, chain IDs, genesis, RPC servers and peers from the network registry,
  `github.com/42chain/network`. To use a local checkout of it, set
  `NETWORK_REGISTRY=/path/to/network`.
- **Release under upgrade.** The checks build the release the network runs from
  its tag. A tag that is missing locally is fetched from
  `github.com/42chain/infinite`. To test from another release, set
  `UPGRADE_FROM=<tag>`, or set `UPGRADE_FROM_BINARY=<path>` to use a binary
  you already have.
- **Reusing a live state.** `upgrade-state-*` fetches the state again on every
  run. With `REUSE_STATE=1`, it reuses the last complete state in
  `build/upgradetest/<network>/`. See also `scripts/upgradetest/`.

### Slower machines

Upstream runs its suites on runners with 8 to 16 CPU. On smaller machines, some
tests fail because they run out of time, not because the code is wrong: `-race`
multiplies CPU and memory use, and system tests wait a fixed time for blocks.
These variables give them more room without changing the tests:

| Variable | Default (as upstream) | Effect |
|---|---|---|
| `CI_TEST_TIMEOUT` | `15m` | Timeout of each Go test binary |
| `CI_TEST_PARALLEL` | one package per CPU | Go test packages run at once (`go test -p`); fewer use less memory (see *Memory* above) |
| `CI_SYSTEM_WAIT_TIME` | `20s` | How long system tests wait for blocks and transactions |
| `CI_SYSTEM_TIMEOUT` | `30m` | Timeout of all the system tests |

For example, on 4 CPU and 16 GB (`test-evmd` needs one package at a time
there, see *Memory* above):

```bash
CI_TEST_TIMEOUT=45m CI_TEST_PARALLEL=1 CI_SYSTEM_WAIT_TIME=60s CI_SYSTEM_TIMEOUT=90m scripts/ci/run.sh ci
```

A test that passes with more room but fails with the defaults is slow, not
broken. Report a test that fails in both cases.

## Continuous integration

Two workflows run the checks, each job with `scripts/ci/run.sh <check>`. On
failure, the logs are kept as an artifact of the run.

| Workflow | When | What runs |
|---|---|---|
| `infinite-ci.yml` | Pull requests and pushes to `main` | The `quick` checks, on GitHub-hosted runners |
| | Pushes to `release/**` | The `quick` checks, then the heavy checks: `upstream` group and `upgrade-system` |
| | By hand, on any branch | The checks or groups named in *checks*; empty runs the group `ci` |
| `infinite-upgrade-state.yml` | Version tags `v*`, and by hand on any branch (choose the network) | `upgrade-state-mainnet`, `upgrade-state-testnet` |

The heavy checks and the upgrade on live state run only where a runner for them
is configured (see below), when a release is being prepared or when started by
hand, not on every change. Each started run waits for the `quick`
checks it includes and skips the heavy ones if they fail.

A third workflow, `infinite-release.yml`, runs on version tags `v*` and checks
nothing: it builds `infinited` with `make build-infinited` on Linux x86_64 and
ARM64, verifies that each binary reports the tag's version, and creates a draft
release with the archives, `checksums.txt` and the tag's section of
`CHANGELOG.md`.

### Running a check by hand

A test needs no release branch and no extra commit: push the branch you are
working on to the repository (that alone starts nothing) and start the
workflow on it, from Actions → *Infinite CI* → *Run workflow*, or:

```bash
gh workflow run infinite-ci.yml --ref <branch>                                # the group ci
gh workflow run infinite-ci.yml --ref <branch> -f checks=upgrade-system       # one check
gh workflow run infinite-ci.yml --ref <branch> -f checks="test-system build"  # several checks or groups
gh workflow run infinite-upgrade-state.yml --ref <branch> -f network=testnet  # live state of one network
```

*checks* takes the names of `scripts/ci/run.sh list`, except `upgrade-state-*`,
which run in `infinite-upgrade-state.yml`.

To test changes that are not committed yet, run the check on the runner's
machine over SSH, with the same script. Copy the working tree to a directory of
its own, outside the runner's work directory, and do not run it while the
runner has a job: both would use the same local ports.

```bash
rsync -a --delete --exclude build/ ./ <runner-host>:ci-manual/infinite/
ssh <runner-host> 'cd ci-manual/infinite && scripts/ci/run.sh upgrade-system'
```

### Where the heavy checks run

The heavy checks need more memory and time than a standard GitHub-hosted runner
reliably gives. In GitHub Actions they run on the runner whose label is in the
repository variable `INFINITE_HEAVY_RUNNER`. Where that variable is not set, the
heavy jobs and the upgrade on live state are skipped, with a notice in the run.
Any of them can be run locally (see *Running the checks*).

### Repository variables

Settings → Secrets and variables → Actions → Variables:

| Variable | Use |
|---|---|
| `INFINITE_HEAVY_RUNNER` | Label of the self-hosted runner for heavy jobs. Without it, the heavy jobs are skipped |
| `CI_TEST_TIMEOUT`, `CI_TEST_PARALLEL`, `CI_SYSTEM_WAIT_TIME` | The settings for slower machines above |
| `NETWORK_REGISTRY` | Base URL of the network registry's files, if not the default |

### Self-hosted runner

Never attach one to a public repository: anyone can run code on it by opening
a pull request from a fork.

1. Use a dedicated machine or virtual machine. Never use a validator or any
   machine with keys. Recommended: 8 CPU, 32 GB RAM, 100 GB disk, Linux x86-64.
   It needs internet access, Docker, git, curl, jq, build tools (gcc, make) and
   Python 3 with PyYAML (on Debian and Ubuntu, `python3-yaml`). The workflows
   install Go, Foundry and Node.js; on a self-hosted runner they use the
   system's Python, because `actions/setup-python` has no builds for every
   distribution.
2. Register it: Settings → Actions → Runners → New self-hosted runner, and give
   it a label, for example `infinite-heavy`.
3. Run one runner per machine, so that two jobs never share the local ports.
4. Set the repository variable `INFINITE_HEAVY_RUNNER` to that label.

The runner's machine can stay off between releases. GitHub keeps a job for a
self-hosted runner in the queue for up to 24 hours: start the machine, and the
queued jobs run.

### Upstream workflows

Upstream's workflow files stay unchanged. Disable in Actions (… → Disable
workflow) the ones that cannot run in this repository:

- **They need Depot runners, which are upstream's paid service.**
  `test.yml`, `system-test.yml`, `lint.yml`, `jsonrpc-compatibility.yml`,
  `build.yml`. Without those runners, their jobs wait in the queue until they
  time out. The same checks run in `infinite-ci.yml`.
- **They publish to upstream's services.** `bsr-push.yml`,
  `trigger-docs-update.yml`.
- **They are not used by this chain.** `dependencies.yml`, `stale.yml`.
