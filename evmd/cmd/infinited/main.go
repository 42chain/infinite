package main

import (
	"fmt"
	"os"

	"github.com/cosmos/evm/evmd/cmd/infinited/cmd"

	clienthelpers "cosmossdk.io/client/v2/helpers"

	svrcmd "github.com/cosmos/cosmos-sdk/server/cmd"
)

func main() {
	cmd.SetupSDKConfig()

	// The evmd root command resolves its default home with the SDK helper, which
	// honours --home and NODE_HOME before falling back to ~/.evmd.
	home, err := clienthelpers.GetNodeHomeDirectory(cmd.NodeHomeDirName)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.Setenv("NODE_HOME", home); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	rootCmd := cmd.NewRootCmd()
	if err := svrcmd.Execute(rootCmd, cmd.AppName, home); err != nil {
		fmt.Fprintln(rootCmd.OutOrStderr(), err)
		os.Exit(1)
	}
}
