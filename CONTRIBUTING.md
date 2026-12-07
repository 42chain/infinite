# Contributing to Infinite Drive

Thank you for your interest in contributing. This repository holds the
Infinite Drive protocol, built on [Cosmos EVM](https://github.com/cosmos/evm).

## Before you start

- **Open an issue first.** Every pull request must link an existing
  [issue](https://github.com/42chain/infinite/issues) that explains the
  problem or the motivation. Pull requests without one are not reviewed. For a
  bug, include the steps to reproduce it and its impact: how severe it is, who
  is affected, and what else it touches.
- **Security vulnerabilities are not reported in issues.** Follow
  [SECURITY.md](SECURITY.md).
- **Documentation** of the protocol and of running a node is published at
  [42chain.org/docs](https://42chain.org/docs) and maintained apart from this
  repository. Propose changes to it there.

## Upstream code

Most of this repository is upstream Cosmos EVM. This chain's own code lives in
known places, listed in [AGENTS.md](AGENTS.md#this-chains-code).

- Changes to upstream code are kept to what this chain needs, and as small as
  possible, so that new upstream releases can be merged.
- A bug in upstream code is fixed here when this chain needs the fix, and is
  also reported to [Cosmos EVM](https://github.com/cosmos/evm/issues), so that
  it is fixed at its source.

## Pull requests

- Create your branch from `main`.
- Use the [conventional commit](https://www.conventionalcommits.org/en/v1.0.0/#summary)
  format for the pull request title and the commit messages (`feat:`, `fix:`,
  `test:`, `ci:`, `docs:`, `chore:`).
- Explain what changes and why, and how to review it.
- Run the checks before submitting: `scripts/ci/run.sh quick`, and the checks
  of what you changed. [BUILDING.md](BUILDING.md) explains how to build and
  test, and [scripts/ci/README.md](scripts/ci/README.md) lists every check.
- [Signing your commits](https://docs.github.com/en/authentication/managing-commit-signature-verification/signing-commits)
  is recommended.

## License

This project is licensed under the [Apache License 2.0](LICENSE). By submitting
a contribution, you agree that it is licensed under the same terms, as section
5 of the license states.
