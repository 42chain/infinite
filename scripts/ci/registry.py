#!/usr/bin/env python3
"""Reads the network registry (github.com/42chain/network) for the test scripts.

Usage: registry.py <query> [network] [out-file]

  networks                    network ids, one per line; the first is the main network
  release <network>           release the network runs: its last upgrade, else its genesis release
  chain-id <network>          Cosmos chain ID
  evm-chain-id <network>      EVM chain ID
  denom <network>             base denomination of the native unit
  rpcs <network>              CometBFT RPC URLs, comma-separated
  peers <network>             P2P peer addresses, comma-separated
  genesis <network> <out>     writes the genesis file to <out>, after checking its SHA-256

Environment: NETWORK_REGISTRY, a local checkout of the registry or the base URL
of its files (default: the main branch of github.com/42chain/network).
Requires PyYAML.
"""

import hashlib
import os
import sys
import urllib.request
from pathlib import Path

import yaml

DEFAULT_REGISTRY = "https://raw.githubusercontent.com/42chain/network/main"


def read(path):
    source = os.environ.get("NETWORK_REGISTRY") or DEFAULT_REGISTRY
    if "://" not in source:
        return (Path(source) / path).read_bytes()
    request = urllib.request.Request(f"{source.rstrip('/')}/{path}", headers={"User-Agent": "registry-reader"})
    with urllib.request.urlopen(request, timeout=60) as response:
        return response.read()


def load(path):
    return yaml.safe_load(read(path)) or []


def main(argv):
    if not argv:
        sys.exit(__doc__)
    query, args = argv[0], argv[1:]
    if query == "networks":
        print("\n".join(load("networks.yaml")))
        return
    if not args:
        sys.exit(f"registry: {query} needs a network")
    network = args[0]
    if network not in load("networks.yaml"):
        sys.exit(f"registry: unknown network {network}")
    folder = f"networks/{network}"
    info = load(f"{folder}/network.yaml")

    if query == "release":
        upgrades = load(f"{folder}/upgrades.yaml")
        print(upgrades[-1]["release"] if upgrades else info["genesis"]["release"])
    elif query == "chain-id":
        print(info["chainId"])
    elif query == "evm-chain-id":
        print(info["evmChainId"])
    elif query == "denom":
        print(info["unit"]["base"])
    elif query == "rpcs":
        print(",".join(e["url"] for e in load(f"{folder}/providers.yaml") if e["service"] == "comet"))
    elif query == "peers":
        print(",".join(e["address"] for e in load(f"{folder}/peers.yaml")))
    elif query == "genesis":
        if len(args) < 2:
            sys.exit("registry: genesis needs an output file")
        raw = read(f"{folder}/genesis.json")
        digest = hashlib.sha256(raw).hexdigest()
        if digest != info["genesis"]["sha256"]:
            sys.exit(f"registry: genesis of {network} has SHA-256 {digest}, network.yaml says {info['genesis']['sha256']}")
        Path(args[1]).write_bytes(raw)
    else:
        sys.exit(f"registry: unknown query {query}\n\n{__doc__}")


if __name__ == "__main__":
    main(sys.argv[1:])
