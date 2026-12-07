# Building and testing

How to build the `infinited` binary from source and run its tests. To run a
node on the networks, see the [documentation](https://42chain.org/docs).

## Requirements

- **Go**: the version in [`evmd/go.mod`](evmd/go.mod).
- **A C compiler**: the build uses CGO. On macOS, the Xcode Command Line Tools
  (`xcode-select --install`); on Debian or Ubuntu, `build-essential`.
- **make** and **git**.

## Build

From the root of the repository:

```bash
make build-infinited      # builds build/infinited
make install-infinited    # or installs infinited in $(go env GOPATH)/bin
```

```bash
./build/infinited version          # the version, from the git tag
./build/infinited version --long   # also the commit, Go and the dependencies
```

To build a release, check out its tag first (`git checkout v0.7.5-1`). The
targets take upstream's build options, for example
`COSMOS_BUILD_OPTIONS=nostrip` to keep debug symbols, or `BUILDDIR=<dir>` to
build elsewhere.

## Run a local node

```bash
make start-devnet-node
```

Builds `infinited` and starts one validator on the devnet network profile:
mainnet's coin and parameters, short governance periods, and its own chain ID
(`infinite_421018999-1`), so that nothing signed on it is valid on a live
network. It prints a funded development account and its private key, for
wallets and tools such as MetaMask, Foundry or Hardhat:

- Ethereum JSON-RPC: `http://127.0.0.1:8545` (WebSocket `ws://127.0.0.1:8546`)
- CometBFT RPC: `http://127.0.0.1:26657`

The node lives in `~/.infinited-devnet` (`DEVNET_HOME` changes it) and stops
with Ctrl+C. Started again, it asks whether to keep its chain or reset it;
`scripts/devnet/start-node.sh -y` resets it and `-n` keeps it, without asking.

## Test

Tests use the `test` build tag. The application and this chain's code are in
the `evmd` module, tested from its directory:

```bash
cd evmd
go test -tags=test ./cmd/infinited/... ./networks/... ./upgrades/... ./tests/communitypool/...
```

Upstream's library, in the root module:

```bash
make test-unit
```

## Integrity checks

All the checks of the repository, the same ones its CI runs, are one command
each. They need more tools (make, Docker, Foundry, Node.js, Python); `doctor`
lists what this machine has and which checks it can run:

```bash
scripts/ci/run.sh doctor   # tools of this machine and the checks it can run
scripts/ci/run.sh quick    # build, lint and this chain's tests
```

See [scripts/ci/README.md](scripts/ci/README.md) for every check.
