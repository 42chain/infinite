// Package upgradetest runs the current application on a copy of the state of a
// node, in process and without consensus, to test network upgrades and any other
// behaviour against real network state.
//
// A Fork opens the application database of a node home (for example one
// restored with state sync by the binary currently running on the network),
// optionally applies an upgrade the way a validator does when it restarts with
// the new binary at the approved height, and executes blocks on top of it:
//
//	f, err := upgradetest.Open(upgradetest.Options{StateDir: home, Upgrade: "v0.7.5-1"})
//	defer f.Close()
//	err = f.NextBlock() // upgrade block
//	ctx := f.Context()  // query any keeper of f.App
//
// The state directory is copied; the original is never modified.
package upgradetest

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"sync"
	"time"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/evm/evmd"
	"github.com/cosmos/evm/evmd/cmd/infinited/cmd"
	"github.com/cosmos/evm/evmd/networks"
	srvflags "github.com/cosmos/evm/server/flags"

	"cosmossdk.io/log/v2"

	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/store/v2/rootmulti"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
)

// Options configures a Fork.
type Options struct {
	// StateDir is a node home directory holding config/genesis.json and
	// data/application.db. It is copied before use.
	StateDir string
	// Upgrade, when set, is the name of a network upgrade applied at the next
	// height: the plan is scheduled as if approved by governance and the node
	// restarts with the upgrade's store loader.
	Upgrade string
	// EVMChainID overrides the EVM chain ID, which otherwise comes from the
	// network profile of the state's chain ID.
	EVMChainID uint64
	// Time is the time of the first executed block. Defaults to now.
	Time time.Time
	// BlockInterval is the time between executed blocks. Defaults to 6s.
	BlockInterval time.Duration
	// Logger defaults to a no-op logger.
	Logger log.Logger
}

// Fork is the current application running on a copy of a node's state.
type Fork struct {
	// App is the application. Use Context to read or write its state.
	App *evmd.EVMD
	// ChainID is the Cosmos chain ID of the state.
	ChainID string

	dir      string
	db       dbm.DB
	height   int64
	time     time.Time
	interval time.Duration
	proposer sdk.ConsAddress
}

var sdkConfig sync.Once

// Open copies the state of opts.StateDir and loads it into the application.
func Open(opts Options) (f *Fork, err error) {
	if opts.StateDir == "" {
		return nil, errors.New("upgradetest: StateDir is required")
	}
	sdkConfig.Do(cmd.SetupSDKConfig)

	chainID, err := genesisChainID(filepath.Join(opts.StateDir, "config", "genesis.json"))
	if err != nil {
		return nil, err
	}
	evmChainID := opts.EVMChainID
	if evmChainID == 0 {
		p, ok := networks.ProfileByChainID(chainID)
		if !ok {
			return nil, fmt.Errorf("upgradetest: no network profile for chain ID %s; set Options.EVMChainID", chainID)
		}
		evmChainID = p.EVMChainID
	}
	if opts.Upgrade != "" && !slices.Contains(evmd.NetworkUpgradeNames(), opts.Upgrade) {
		return nil, fmt.Errorf("upgradetest: unknown network upgrade %q; known: %v", opts.Upgrade, evmd.NetworkUpgradeNames())
	}

	dir, err := os.MkdirTemp("", "upgradetest-")
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(dir)
		}
	}()
	dataDir := filepath.Join(dir, "data")
	if err := os.CopyFS(filepath.Join(dataDir, "application.db"), os.DirFS(filepath.Join(opts.StateDir, "data", "application.db"))); err != nil {
		return nil, fmt.Errorf("upgradetest: copy state: %w", err)
	}

	db, err := dbm.NewDB("application", dbm.GoLevelDBBackend, dataDir)
	if err != nil {
		return nil, err
	}
	height := rootmulti.GetLatestVersion(db)
	if height == 0 {
		return nil, fmt.Errorf("upgradetest: no committed state in %s", opts.StateDir)
	}

	// What the previous binary writes to disk when it halts at the upgrade height.
	if opts.Upgrade != "" {
		info, err := json.Marshal(upgradetypes.Plan{Name: opts.Upgrade, Height: height + 1})
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dataDir, upgradetypes.UpgradeInfoFilename), info, 0o600); err != nil {
			return nil, err
		}
	}

	logger := opts.Logger
	if logger == nil {
		logger = log.NewNopLogger()
	}
	appOpts := simtestutil.AppOptionsMap{flags.FlagHome: dir, srvflags.EVMChainID: evmChainID}
	app := evmd.NewExampleApp(logger, db, true, appOpts, baseapp.SetChainID(chainID))

	f = &Fork{
		App: app, ChainID: chainID,
		dir: dir, db: db, height: height,
		time: opts.Time, interval: opts.BlockInterval,
	}
	if f.time.IsZero() {
		f.time = time.Now().UTC()
	}
	if f.interval == 0 {
		f.interval = 6 * time.Second
	}

	ctx := f.Context()
	if opts.Upgrade != "" {
		// The plan as it sits in the upgrade store once governance approved it.
		plan := upgradetypes.Plan{Name: opts.Upgrade, Height: height + 1}
		if err := app.UpgradeKeeper.ScheduleUpgrade(ctx, plan); err != nil {
			return nil, fmt.Errorf("upgradetest: schedule upgrade: %w", err)
		}
	}

	validators, err := app.StakingKeeper.GetBondedValidatorsByPower(ctx)
	if err != nil {
		return nil, err
	}
	if len(validators) == 0 {
		return nil, errors.New("upgradetest: no bonded validator in state")
	}
	if f.proposer, err = validators[0].GetConsAddr(); err != nil {
		return nil, err
	}
	return f, nil
}

// Height returns the height of the last committed block.
func (f *Fork) Height() int64 { return f.height }

// Context returns a context on the committed state at the last height. Writes
// through it are committed with the next block.
func (f *Fork) Context() sdk.Context {
	//nolint:staticcheck // the committed state itself, which NewContext and NewNextBlockContext do not give
	return f.App.NewUncachedContext(false, cmtproto.Header{ChainID: f.ChainID, Height: f.height, Time: f.time})
}

// NextBlock executes and commits an empty block proposed by the validator with
// the most voting power. The first block after Open with an Upgrade applies it.
func (f *Fork) NextBlock() error {
	f.time = f.time.Add(f.interval)
	if _, err := f.App.FinalizeBlock(&abci.RequestFinalizeBlock{
		Height: f.height + 1, Time: f.time, ProposerAddress: f.proposer,
	}); err != nil {
		return fmt.Errorf("upgradetest: finalize block %d: %w", f.height+1, err)
	}
	if _, err := f.App.Commit(); err != nil {
		return fmt.Errorf("upgradetest: commit block %d: %w", f.height+1, err)
	}
	f.height++
	return nil
}

// Stores returns the sorted names of the KV stores committed at the last height.
func (f *Fork) Stores() ([]string, error) {
	ci, err := f.App.CommitMultiStore().(*rootmulti.Store).GetCommitInfo(f.height)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(ci.StoreInfos))
	for _, si := range ci.StoreInfos {
		names = append(names, si.Name)
	}
	sort.Strings(names)
	return names, nil
}

// VersionMap returns the module version map stored by the upgrade module.
func (f *Fork) VersionMap() (module.VersionMap, error) {
	return f.App.UpgradeKeeper.GetModuleVersionMap(f.Context())
}

// Close releases the application and deletes the copied state.
func (f *Fork) Close() error {
	return errors.Join(f.App.Close(), os.RemoveAll(f.dir))
}

func genesisChainID(path string) (string, error) {
	bz, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("upgradetest: read genesis: %w", err)
	}
	var g struct {
		ChainID string `json:"chain_id"`
	}
	if err := json.Unmarshal(bz, &g); err != nil {
		return "", fmt.Errorf("upgradetest: parse genesis: %w", err)
	}
	if g.ChainID == "" {
		return "", fmt.Errorf("upgradetest: no chain_id in %s", path)
	}
	return g.ChainID, nil
}
