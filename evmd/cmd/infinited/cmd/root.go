// Package cmd builds the infinited command line on top of the evmd one: same
// application and commands, with the names, home directory, address prefix and
// network parameters of the mainnet, testnet and devnet networks.
package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cast"
	"github.com/spf13/cobra"

	cmtcfg "github.com/cometbft/cometbft/config"

	evmdcmd "github.com/cosmos/evm/evmd/cmd/evmd/cmd"
	"github.com/cosmos/evm/evmd/networks"
	srvflags "github.com/cosmos/evm/server/flags"
	"github.com/cosmos/evm/utils"

	confixcmd "cosmossdk.io/tools/confix/cmd"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	sdkserver "github.com/cosmos/cosmos-sdk/server"
	sdk "github.com/cosmos/cosmos-sdk/types"
	genutilcli "github.com/cosmos/cosmos-sdk/x/genutil/client/cli"
)

const (
	// AppName is the binary name and the prefix of its environment variables.
	AppName = "infinited"
	// NodeHomeDirName is the default node home directory, relative to $HOME.
	NodeHomeDirName = ".infinited"

	appDescription = "Infinite Drive. Powered by improbability."
	bech32Prefix   = "infinite"
)

// SetupSDKConfig sets the Bech32 prefixes and seals the SDK configuration.
func SetupSDKConfig() {
	cfg := sdk.GetConfig()
	cfg.SetBech32PrefixForAccount(bech32Prefix, bech32Prefix+sdk.PrefixPublic)
	cfg.SetBech32PrefixForValidator(
		bech32Prefix+sdk.PrefixValidator+sdk.PrefixOperator,
		bech32Prefix+sdk.PrefixValidator+sdk.PrefixOperator+sdk.PrefixPublic,
	)
	cfg.SetBech32PrefixForConsensusNode(
		bech32Prefix+sdk.PrefixValidator+sdk.PrefixConsensus,
		bech32Prefix+sdk.PrefixValidator+sdk.PrefixConsensus+sdk.PrefixPublic,
	)
	cfg.Seal()
}

// NewRootCmd returns the evmd root command adapted for infinited.
func NewRootCmd() *cobra.Command {
	rootCmd := evmdcmd.NewRootCmd()
	rootCmd.Use = AppName
	rootCmd.Short = appDescription

	wrapInit(mustFind(rootCmd, "init"))
	wrapStart(mustFind(rootCmd, "start"))
	setTestnetDaemonHome(mustFind(mustFind(rootCmd, "testnet"), "init-files"))
	return rootCmd
}

func mustFind(root *cobra.Command, name string) *cobra.Command {
	for _, c := range root.Commands() {
		if c.Name() == name {
			return c
		}
	}
	panic(fmt.Sprintf("infinited: %q command not found in the evmd root command", name))
}

// wrapInit makes init produce a node ready for the network selected by
// --chain-id: genesis with the network parameters, and client.toml, app.toml and
// config.toml set for it. No post-processing of the generated files is needed.
func wrapInit(cmd *cobra.Command) {
	sdkRunE := cmd.RunE
	cmd.Long = strings.TrimSpace(cmd.Long) + fmt.Sprintf(
		"\n\nThe --chain-id flag is required and selects the network: %s.",
		strings.Join(networks.KnownChainIDs(), ", "),
	)

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		chainID, err := cmd.Flags().GetString(flags.FlagChainID)
		if err != nil {
			return err
		}
		profile, err := networks.MustProfileByChainID(chainID)
		if err != nil {
			return err
		}

		// Module defaults derived from sdk.DefaultBondDenom (staking, mint, gov) use
		// the network denom. This only affects this init process.
		if err := cmd.Flags().Set(genutilcli.FlagDefaultBondDenom, profile.Denom()); err != nil {
			return err
		}
		// The EVM mempool requires CometBFT's "app" mempool. init writes config.toml
		// from the server context configuration.
		serverCtx := sdkserver.GetServerContextFromCmd(cmd)
		serverCtx.Config.Mempool.Type = cmtcfg.MempoolTypeApp

		if err := sdkRunE(cmd, args); err != nil {
			return err
		}

		genFile := serverCtx.Config.GenesisFile()
		cdc := client.GetClientContextFromCmd(cmd).Codec
		if err := profile.ApplyToGenesisFile(cdc, genFile); err != nil {
			return fmt.Errorf("failed to apply %s parameters to %s: %w", profile.Name, genFile, err)
		}

		for _, kv := range [][]string{
			{"client", flags.FlagChainID, profile.ChainID},
			{"app", "evm.evm-chain-id", fmt.Sprint(profile.EVMChainID)},
			{"app", "minimum-gas-prices", "0" + profile.Denom()},
		} {
			setCmd := confixcmd.SetCommand()
			setCmd.SetContext(cmd.Context())
			if err := setCmd.RunE(setCmd, kv); err != nil {
				return fmt.Errorf("failed to set %s in %s.toml: %w", kv[1], kv[0], err)
			}
		}

		cmd.PrintErrf("Initialized %s (chain ID %s, EVM chain ID %d, denom %s)\n",
			profile.Name, profile.ChainID, profile.EVMChainID, profile.Denom())
		return nil
	}
}

// setTestnetDaemonHome makes testnet init-files name the node home directories
// after the binary instead of evmd.
func setTestnetDaemonHome(cmd *cobra.Command) {
	f := cmd.Flags().Lookup("node-daemon-home")
	if f == nil {
		panic("infinited: testnet init-files has no --node-daemon-home flag")
	}
	if err := f.Value.Set(AppName); err != nil {
		panic(err)
	}
	f.DefValue = AppName
}

// wrapStart refuses to start a known network with a wrong EVM chain ID.
func wrapStart(cmd *cobra.Command) {
	next := cmd.PreRunE
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		v := sdkserver.GetServerContextFromCmd(cmd).Viper
		chainID := cast.ToString(v.Get(flags.FlagChainID))
		if chainID == "" {
			var err error
			if chainID, err = utils.GetChainIDFromHome(cast.ToString(v.Get(flags.FlagHome))); err != nil {
				return err
			}
		}
		if err := networks.ValidateEVMChainID(chainID, cast.ToUint64(v.Get(srvflags.EVMChainID))); err != nil {
			return err
		}
		if next != nil {
			return next(cmd, args)
		}
		return nil
	}
}
