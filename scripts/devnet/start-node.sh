#!/usr/bin/env bash
# Starts a local devnet node: one validator on the devnet network profile
# (evmd/networks), with a funded development account and the Ethereum JSON-RPC
# on 127.0.0.1:8545, for local development and testing. Stop it with Ctrl+C.
#
# Usage: scripts/devnet/start-node.sh [-y | -n]
#
#   -y   reset the node without asking (a fresh chain from block 1)
#   -n   keep the existing node and its chain
#
# Without an option, it asks before resetting an existing node.
#
# Environment:
#   DEVNET_HOME   node home (default ~/.infinited-devnet). It is reset only if
#                 it holds a devnet node: a node of a live network is never
#                 deleted.
#   INFINITED     binary to run; default: built from this repository with
#                 make build-infinited.
#
# The keys are generated for each new chain, in a test keyring inside the node
# home: never use them, or their addresses, on a live network.
set -euo pipefail

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
DEVNET_HOME=${DEVNET_HOME:-$HOME/.infinited-devnet}
CHAIN_ID=infinite_421018999-1
KEYS=(--keyring-backend test --home "$DEVNET_HOME")

log() { echo "start-node: $*" >&2; }

RESET=ask
case "${1:-}" in
-y) RESET=yes ;;
-n) RESET=no ;;
"") ;;
*) sed -n '2,12p' "$0" >&2; exit 2 ;;
esac

if [[ -z "${INFINITED:-}" ]]; then
	make -C "$ROOT" --no-print-directory build-infinited >/dev/null
	INFINITED=$ROOT/build/infinited
fi
infinited() { "$INFINITED" "$@"; }

if [[ -d "$DEVNET_HOME" ]]; then
	GENESIS_CHAIN_ID=$(sed -n 's/.*"chain_id": *"\([^"]*\)".*/\1/p' "$DEVNET_HOME/config/genesis.json" 2>/dev/null | head -n 1)
	if [[ "$GENESIS_CHAIN_ID" != "$CHAIN_ID" ]]; then
		log "$DEVNET_HOME is not a devnet node (chain ID '${GENESIS_CHAIN_ID:-none}'): not touching it."
		log "Set DEVNET_HOME to another directory."
		exit 1
	fi
	if [[ $RESET == ask ]]; then
		if [[ -t 0 ]]; then
			read -r -p "start-node: reset the devnet node in $DEVNET_HOME (its chain is lost)? [y/N] " answer
			[[ $answer == [yY]* ]] && RESET=yes || RESET=no
		else
			RESET=no
		fi
	fi
	[[ $RESET == yes ]] && rm -rf "$DEVNET_HOME"
fi

if [[ ! -d "$DEVNET_HOME" ]]; then
	log "creating a devnet node in $DEVNET_HOME"
	infinited init devnet-node --chain-id "$CHAIN_ID" --home "$DEVNET_HOME" >/dev/null 2>&1
	DENOM=$(sed -n 's/^ *"bond_denom": *"\([^"]*\)".*/\1/p' "$DEVNET_HOME/config/genesis.json" | head -n 1)
	# The network's minimum gas price (fee market), which the gentx pays too.
	GAS_PRICE=$(sed -n 's/^ *"min_gas_price": *"\([0-9]*\).*/\1/p' "$DEVNET_HOME/config/genesis.json" | head -n 1)

	infinited keys add validator "${KEYS[@]}" >/dev/null 2>&1
	infinited keys add dev "${KEYS[@]}" >/dev/null 2>&1
	# 1,000,000 coins (18 decimals) each; the validator stakes 100,000.
	infinited genesis add-genesis-account validator "1000000000000000000000000$DENOM" "${KEYS[@]}"
	infinited genesis add-genesis-account dev "1000000000000000000000000$DENOM" "${KEYS[@]}"
	infinited genesis gentx validator "100000000000000000000000$DENOM" --gas-prices "$GAS_PRICE$DENOM" \
		--chain-id "$CHAIN_ID" "${KEYS[@]}" >/dev/null 2>&1
	infinited genesis collect-gentxs --home "$DEVNET_HOME" >/dev/null 2>&1
	infinited genesis validate --home "$DEVNET_HOME" >/dev/null
fi

DEV=$(infinited keys show dev -a "${KEYS[@]}")
DEV_HEX=$(infinited debug addr "$DEV" 2>/dev/null | sed -n 's/^Address hex: *//p')
DEV_KEY=$(infinited keys unsafe-export-eth-key dev "${KEYS[@]}" 2>/dev/null)
EVM_CHAIN_ID=$(sed -n 's/^evm-chain-id *= *//p' "$DEVNET_HOME/config/app.toml" | head -n 1)
cat >&2 <<EOF

  Devnet node       $DEVNET_HOME
  Chain ID          $CHAIN_ID (EVM chain ID $EVM_CHAIN_ID)
  Ethereum RPC      http://127.0.0.1:8545   (WebSocket ws://127.0.0.1:8546)
  CometBFT RPC      http://127.0.0.1:26657
  Dev account       $DEV  ($DEV_HEX)
  Dev private key   $DEV_KEY   (local devnet only)

EOF

exec "$INFINITED" start --home "$DEVNET_HOME" \
	--json-rpc.enable \
	--json-rpc.api eth,net,web3,txpool,debug \
	--json-rpc.address 127.0.0.1:8545 \
	--json-rpc.ws-address 127.0.0.1:8546
