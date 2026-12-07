package v0_7_5_1

import (
	"fmt"

	"github.com/cosmos/evm/evmd/upgrades"

	"cosmossdk.io/math"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/bech32"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	vestingtypes "github.com/cosmos/cosmos-sdk/x/auth/vesting/types"
)

// genesisVestingAllocation is the allocation of the genesis vesting account of
// mainnet and testnet: 100,000,000 tokens of 18 decimals, in the base denom.
var genesisVestingAllocation = math.NewIntWithDecimal(100_000_000, 18)

// permanentlyLockedAccounts are, per Cosmos chain ID, the multisig accounts that
// received the genesis vesting allocation. The upgrade turns them into permanently
// locked accounts holding exactly that allocation: those funds can never be
// transferred, while the account can still delegate, redelegate, undelegate and
// vote, directly or through authz grantees. Funds above the allocation, such as
// staking rewards, stay spendable.
var permanentlyLockedAccounts = map[string]string{
	"infinite_421018-1":    "infinite10fhk6nsvuw4mhfdtv6zux754n8mz2z39ynqqf7", // mainnet
	"infinite_421018001-1": "infinite1tg5y0a2pyks7negsd7erc5enywf80ycu8vekw5", // testnet
}

// lockGenesisVestingAllocation permanently locks the genesis vesting allocation
// of the network's multisig, when the chain is one of the live networks.
func lockGenesisVestingAllocation(ctx sdk.Context, k upgrades.Keepers) error {
	address, ok := permanentlyLockedAccounts[ctx.ChainID()]
	if !ok {
		return nil
	}
	if err := lockAccountPermanently(ctx, k, address, genesisVestingAllocation); err != nil {
		return err
	}
	ctx.Logger().Info("genesis vesting allocation permanently locked", "address", address, "amount", genesisVestingAllocation)
	return nil
}

// lockAccountPermanently replaces the account at address with a
// PermanentLockedAccount that locks amount of the bond denom, whatever the
// account's current balance. The account keeps its number, sequence and public
// key. Tokens it has bonded or unbonding count as delegated locked funds, up to
// amount, so that undelegating them returns locked funds. Delegations,
// undelegations, redelegations and votes keep working; transferring locked funds,
// from Cosmos or EVM transactions, fails. Funds above amount stay spendable.
func lockAccountPermanently(ctx sdk.Context, k upgrades.Keepers, address string, amount math.Int) error {
	// The address is decoded independently of the configured Bech32 prefix.
	_, bz, err := bech32.DecodeAndConvert(address)
	if err != nil {
		return fmt.Errorf("lock %s: %w", address, err)
	}
	addr := sdk.AccAddress(bz)

	var base *authtypes.BaseAccount
	switch acc := k.AccountKeeper.GetAccount(ctx, addr).(type) {
	case *vestingtypes.PermanentLockedAccount:
		return nil // already locked
	case *vestingtypes.ContinuousVestingAccount:
		base = acc.BaseAccount
	case *vestingtypes.DelayedVestingAccount:
		base = acc.BaseAccount
	case *vestingtypes.PeriodicVestingAccount:
		base = acc.BaseAccount
	case *authtypes.BaseAccount:
		base = acc
	case nil:
		return fmt.Errorf("lock %s: account not found", address)
	default:
		return fmt.Errorf("lock %s: unsupported account type %T", address, acc)
	}

	bondDenom, err := k.StakingKeeper.BondDenom(ctx)
	if err != nil {
		return err
	}
	bonded, err := k.StakingKeeper.GetDelegatorBonded(ctx, addr)
	if err != nil {
		return err
	}
	unbonding, err := k.StakingKeeper.GetDelegatorUnbonding(ctx, addr)
	if err != nil {
		return err
	}
	delegated := bonded.Add(unbonding)
	delegatedLocked := math.MinInt(delegated, amount)

	acc, err := vestingtypes.NewPermanentLockedAccount(base, sdk.NewCoins(sdk.NewCoin(bondDenom, amount)))
	if err != nil {
		return fmt.Errorf("lock %s: %w", address, err)
	}
	acc.DelegatedVesting = sdk.NewCoins(sdk.NewCoin(bondDenom, delegatedLocked))
	acc.DelegatedFree = sdk.NewCoins(sdk.NewCoin(bondDenom, delegated.Sub(delegatedLocked)))
	if err := acc.Validate(); err != nil {
		return fmt.Errorf("lock %s: %w", address, err)
	}
	k.AccountKeeper.SetAccount(ctx, acc)
	return nil
}
