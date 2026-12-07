#!/usr/bin/env bash
# Restores the current state of a live network into a local node home, using the
# binary the network runs, so that upgrades can be tested against it
# (evmd/upgrades/upgradetest).
#
# Usage: scripts/upgradetest/fetch-state.sh <network> <out-dir>
#
#   network   mainnet or testnet
#   out-dir   receives home/ (node home with the state), bin/ (built binary)
#             and state.json (network, chain ID, height, binary), written only
#             when the state is complete
#
# Environment:
#   UPGRADE_FROM         release tag the network runs (required unless
#                        UPGRADE_FROM_BINARY is set). The binary is built from
#                        that tag by build-binary.sh.
#   UPGRADE_FROM_BINARY  use this binary instead of building one.
#   EXTRA_RPCS           comma-separated CometBFT RPC URLs added to the
#                        published ones (state sync needs at least two).
#   SYNC_TIMEOUT         seconds to wait for state sync (default 1200).
#   SNAPSHOT_DISCOVERY_TIMEOUT
#                        seconds to wait for a peer to offer a snapshot
#                        (default 180). State sync needs nodes of the network
#                        that serve snapshots.
#   TRUST_DEPTH          blocks behind the latest block of the trusted
#                        header of state sync (default 20000). Must be more
#                        than the network's snapshot interval, and within the
#                        light client's trust period (168h).
set -euo pipefail

NETWORK=${1:?network (mainnet|testnet)}
OUT=${2:?output directory}
SYNC_TIMEOUT=${SYNC_TIMEOUT:-1200}
SNAPSHOT_DISCOVERY_TIMEOUT=${SNAPSHOT_DISCOVERY_TIMEOUT:-180}
TRUST_DEPTH=${TRUST_DEPTH:-20000}
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
ASSETS=https://assets.infinitedrive.xyz/$NETWORK

mkdir -p "$OUT/bin"
OUT=$(cd "$OUT" && pwd)
HOME_DIR=$OUT/home
P2P_PORT=36656
RPC_PORT=36657

log() { echo "fetch-state: $*" >&2; }

# Network parameters, from the published network data.
NETWORK_DATA=$(curl -fsSL "$ASSETS/network-data.json")
field() { python3 -c "import json,sys; d=json.load(sys.stdin); print($1)" <<<"$NETWORK_DATA"; }
CHAIN_ID=$(field "d['chain_id']")
EVM_CHAIN_ID=$(field "d['evm_chain_id']")
DENOM=$(field "d['native_currency']['base']")
RPCS=$(field "','.join(e['url'] for e in d['endpoints']['comet-rpc'])")
[[ -z "${EXTRA_RPCS:-}" ]] || RPCS="$RPCS,$EXTRA_RPCS"
RPC1=${RPCS%%,*}
# The light client of state sync requires two RPC servers; a network that
# publishes only one is verified against that one.
[[ "$RPCS" == *,* ]] || RPCS="$RPCS,$RPCS"
log "$NETWORK: chain $CHAIN_ID, EVM chain $EVM_CHAIN_ID, RPC $RPC1"

# The binary the network runs.
if [[ -z "${UPGRADE_FROM_BINARY:-}" ]]; then
	: "${UPGRADE_FROM:?set UPGRADE_FROM to the release tag the network runs, or UPGRADE_FROM_BINARY}"
fi
BIN=$("$ROOT/scripts/upgradetest/build-binary.sh" "${UPGRADE_FROM:-binary}" "$OUT/bin")
log "binary: $BIN"

# A fresh node home configured for state sync. state.json is written last, once
# the state is complete; a home without it is never reused.
rm -rf "$HOME_DIR" "$OUT/state.json"
"$BIN" init upgradetest --chain-id "$CHAIN_ID" --home "$HOME_DIR" >/dev/null 2>&1
curl -fsSL "$ASSETS/genesis.json" -o "$HOME_DIR/config/genesis.json"

LATEST=$(curl -fsSL "$RPC1/block" | python3 -c "import json,sys; print(json.load(sys.stdin)['result']['block']['header']['height'])")
# State sync verifies the snapshot a peer offers forward from the trusted
# header, so the trust height must be below the snapshot. Nodes take snapshots
# every snapshot-interval blocks (app.toml), and with a trusted header above the
# snapshot the light client walks back header by header and times out: the
# trust height is TRUST_DEPTH blocks back, more than a snapshot interval.
TRUST_HEIGHT=$((LATEST > TRUST_DEPTH ? LATEST - TRUST_DEPTH : 1))
TRUST_HASH=$(curl -fsSL "$RPC1/block?height=$TRUST_HEIGHT" | python3 -c "import json,sys; print(json.load(sys.stdin)['result']['block_id']['hash'])")
# Peers: the published P2P endpoints first, then the peers of every RPC node.
# A peer's announced address is used when it is routable; otherwise its IP with
# the announced port, which may be wrong when a node listens elsewhere.
PUBLISHED_PEERS=$(field "','.join(e['url'] for e in d['endpoints']['p2p'])")
RPC_PEERS=$(for rpc in ${RPCS//,/ }; do curl -fsSL -m 20 "$rpc/net_info" | tr -d '\n' || true; echo; done | python3 -c '
import json, sys
peers = []
for line in sys.stdin:
    if not line.strip():
        continue
    for p in json.loads(line)["result"]["peers"]:
        host, _, port = p["node_info"]["listen_addr"].replace("tcp://", "", 1).rpartition(":")
        if host in ("", "0.0.0.0", "127.0.0.1", "localhost"):
            host = p["remote_ip"]
        addr = p["node_info"]["id"] + "@" + host + ":" + port
        if addr not in peers:
            peers.append(addr)
print(",".join(peers))')
PEERS=$(printf '%s,%s' "$PUBLISHED_PEERS" "$RPC_PEERS" | sed 's/^,//; s/,$//')

python3 - "$HOME_DIR/config" "$RPCS" "$TRUST_HEIGHT" "$TRUST_HASH" "$PEERS" "$P2P_PORT" "$RPC_PORT" "$EVM_CHAIN_ID" "$DENOM" <<'PY'
import re, sys
cfg, rpcs, th, thash, peers, p2p, rpc, evm_chain_id, denom = sys.argv[1:]

def section(s, name, key, value):
    start = s.index(f"[{name}]")
    end = s.find("\n[", start + 1)
    end = len(s) if end == -1 else end
    body = re.sub(rf"(?m)^{re.escape(key)} = .*$", f"{key} = {value}", s[start:end], count=1)
    return s[:start] + body + s[end:]

p = f"{cfg}/config.toml"
s = open(p).read()
s = re.sub(r'(?m)^persistent_peers = .*$', f'persistent_peers = "{peers}"', s, count=1)
s = re.sub(r'(?m)^pprof_laddr = .*$', 'pprof_laddr = ""', s, count=1)
s = section(s, "rpc", "laddr", f'"tcp://127.0.0.1:{rpc}"')
s = section(s, "p2p", "laddr", f'"tcp://0.0.0.0:{p2p}"')
s = section(s, "mempool", "type", '"app"')
for k, v in {"enable": "true", "rpc_servers": f'"{rpcs}"', "trust_height": th, "trust_hash": f'"{thash}"'}.items():
    s = section(s, "statesync", k, v)
open(p, "w").write(s)

p = f"{cfg}/app.toml"
s = open(p).read()
s = re.sub(r'(?m)^minimum-gas-prices = .*$', f'minimum-gas-prices = "0{denom}"', s, count=1)
s = re.sub(r'(?m)^evm-chain-id = .*$', f'evm-chain-id = {evm_chain_id}', s, count=1)
for name in ("api", "grpc", "grpc-web", "json-rpc"):
    if f"[{name}]" in s:
        s = section(s, name, "enable", "false")
open(p, "w").write(s)
PY

log "state sync from height ~$TRUST_HEIGHT"
"$BIN" start --home "$HOME_DIR" --chain-id "$CHAIN_ID" >"$OUT/node.log" 2>&1 &
NODE_PID=$!
cleanup_node() { kill "$NODE_PID" 2>/dev/null || true; wait "$NODE_PID" 2>/dev/null || true; }
trap cleanup_node EXIT

deadline=$((SECONDS + SYNC_TIMEOUT))
discovery_deadline=$((SECONDS + SNAPSHOT_DISCOVERY_TIMEOUT))
while :; do
	if ! kill -0 "$NODE_PID" 2>/dev/null; then
		log "node exited; see $OUT/node.log"; exit 1
	fi
	if (( SECONDS > discovery_deadline )) && ! grep -q 'Discovered new snapshot' "$OUT/node.log"; then
		log "no peer offered a state sync snapshot in ${SNAPSHOT_DISCOVERY_TIMEOUT}s:"
		log "the network's nodes must serve snapshots (app.toml [state-sync] snapshot-interval > 0)"
		exit 1
	fi
	STATUS=$(curl -fsS "http://127.0.0.1:$RPC_PORT/status" 2>/dev/null || true)
	if [[ -n "$STATUS" ]] && python3 -c "
import json,sys
s=json.load(sys.stdin)['result']['sync_info']
sys.exit(0 if not s['catching_up'] and int(s['latest_block_height']) > $TRUST_HEIGHT else 1)" <<<"$STATUS"; then
		break
	fi
	if (( SECONDS > deadline )); then
		log "state sync did not finish in ${SYNC_TIMEOUT}s; see $OUT/node.log"; exit 1
	fi
	sleep 5
done

HEIGHT=$(python3 -c "import json,sys; print(json.load(sys.stdin)['result']['sync_info']['latest_block_height'])" <<<"$STATUS")
cleanup_node
python3 -c "import json,sys; json.dump(dict(network=sys.argv[1], chain_id=sys.argv[2], height=int(sys.argv[3]), binary=sys.argv[4]), open(sys.argv[5], 'w'), indent=1)" \
	"$NETWORK" "$CHAIN_ID" "$HEIGHT" "${UPGRADE_FROM:-$BIN}" "$OUT/state.json"
log "state of $CHAIN_ID at height $HEIGHT in $HOME_DIR"
echo "$HOME_DIR"
