// Package networks holds the parameters of the mainnet, testnet and devnet
// networks: chain IDs, the native coin, and the module parameters that a new
// genesis starts with.
package networks

import (
	"fmt"
	"sort"
	"strings"
)

var profiles = map[string]Profile{}

func register(p Profile) Profile {
	if _, dup := profiles[p.ChainID]; dup {
		panic(fmt.Sprintf("networks: duplicate profile for chain ID %s", p.ChainID))
	}
	profiles[p.ChainID] = p
	return p
}

// ProfileByChainID returns the network profile for a Cosmos chain ID.
func ProfileByChainID(chainID string) (Profile, bool) {
	p, ok := profiles[chainID]
	return p, ok
}

// MustProfileByChainID is ProfileByChainID returning an error that lists the known
// chain IDs when the chain ID is not registered.
func MustProfileByChainID(chainID string) (Profile, error) {
	if p, ok := ProfileByChainID(chainID); ok {
		return p, nil
	}
	return Profile{}, fmt.Errorf("unknown chain ID %q; known chain IDs: %s", chainID, strings.Join(KnownChainIDs(), ", "))
}

// KnownChainIDs returns the registered Cosmos chain IDs, sorted.
func KnownChainIDs() []string {
	ids := make([]string, 0, len(profiles))
	for id := range profiles {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// ValidateEVMChainID guards against a node starting a known network with the wrong
// EVM chain ID. The EVM chain ID is read from each node's app.toml, not from state,
// and cosmos/evm falls back to 262144 when it is missing; a mismatch makes the node
// compute different results from the rest of the network. Unknown Cosmos chain IDs
// (tests, ad-hoc local chains) are not checked.
func ValidateEVMChainID(chainID string, evmChainID uint64) error {
	p, ok := ProfileByChainID(chainID)
	if !ok {
		return nil
	}
	if evmChainID != p.EVMChainID {
		return fmt.Errorf(
			"EVM chain ID mismatch for %s (%s): configured %d, expected %d; set evm-chain-id = %d in the [evm] section of app.toml",
			chainID, p.Name, evmChainID, p.EVMChainID, p.EVMChainID,
		)
	}
	return nil
}
