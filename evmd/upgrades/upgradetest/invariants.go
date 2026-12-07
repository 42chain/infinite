package upgradetest

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// CheckSupply verifies that the total supply of every denom equals the sum of
// all account balances.
func (f *Fork) CheckSupply() error {
	ctx := f.Context()
	balances := sdk.NewCoins()
	f.App.BankKeeper.IterateAllBalances(ctx, func(_ sdk.AccAddress, c sdk.Coin) bool {
		balances = balances.Add(c)
		return false
	})
	supply := sdk.NewCoins()
	f.App.BankKeeper.IterateTotalSupply(ctx, func(c sdk.Coin) bool {
		supply = supply.Add(c)
		return false
	})
	if !supply.Equal(balances) {
		return fmt.Errorf("total supply %s differs from the sum of balances %s", supply, balances)
	}
	return nil
}
