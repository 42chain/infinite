package v0_7_5_1_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	tmproto "github.com/cometbft/cometbft/proto/tendermint/types"

	"github.com/cosmos/evm/evmd"
	"github.com/cosmos/evm/evmd/upgrades"
	"github.com/cosmos/evm/evmd/upgrades/v0_7_5_1"
	"github.com/cosmos/evm/testutil/constants"

	"cosmossdk.io/math"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/bech32"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	vestingtypes "github.com/cosmos/cosmos-sdk/x/auth/vesting/types"
	"github.com/cosmos/cosmos-sdk/x/authz"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

func TestLockAccountPermanently(t *testing.T) {
	const chainID = "infinite_421018-1"
	address := v0_7_5_1.PermanentlyLockedAccounts[chainID]

	app := evmd.Setup(t, chainID, constants.ExampleChainID.EVMChainID)
	now := time.Now().UTC()
	ctx := app.NewContextLegacy(false, tmproto.Header{Height: 1, ChainID: chainID, Time: now})

	_, bz, err := bech32.DecodeAndConvert(address)
	require.NoError(t, err)
	addr := sdk.AccAddress(bz)
	addrStr, err := app.AccountKeeper.AddressCodec().BytesToString(addr)
	require.NoError(t, err)
	other := sdk.AccAddress([]byte("other_account_______"))
	grantee := sdk.AccAddress([]byte("authz_grantee_______"))

	bondDenom, err := app.StakingKeeper.BondDenom(ctx)
	require.NoError(t, err)
	tokens := func(n int64) math.Int { return math.NewIntWithDecimal(n, 18) }
	coins := func(amount math.Int) sdk.Coins { return sdk.NewCoins(sdk.NewCoin(bondDenom, amount)) }

	validators, err := app.StakingKeeper.GetAllValidators(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, validators)
	valAddr := validators[0].GetOperator()
	validator, err := app.StakingKeeper.GetValidator(ctx, mustValAddress(t, valAddr))
	require.NoError(t, err)

	// The genesis vesting account: the allocation plus 150 tokens received later,
	// with 10 tokens delegated before the upgrade.
	funds := v0_7_5_1.GenesisVestingAllocation.Add(tokens(150))
	base := app.AccountKeeper.NewAccountWithAddress(ctx, addr).(*authtypes.BaseAccount)
	vesting, err := vestingtypes.NewContinuousVestingAccount(base, coins(v0_7_5_1.GenesisVestingAllocation), now.Add(-time.Hour).Unix(), now.Add(3*time.Hour).Unix())
	require.NoError(t, err)
	app.AccountKeeper.SetAccount(ctx, vesting)
	require.NoError(t, app.BankKeeper.MintCoins(ctx, minttypes.ModuleName, coins(funds)))
	require.NoError(t, app.BankKeeper.SendCoinsFromModuleToAccount(ctx, minttypes.ModuleName, addr, coins(funds)))
	_, err = app.StakingKeeper.Delegate(ctx, addr, tokens(10), stakingtypes.Unbonded, validator, true)
	require.NoError(t, err)

	require.NoError(t, v0_7_5_1.LockAccountPermanently(ctx, keepers(app), address, v0_7_5_1.GenesisVestingAllocation))

	acc, ok := app.AccountKeeper.GetAccount(ctx, addr).(*vestingtypes.PermanentLockedAccount)
	require.True(t, ok, "account is permanently locked")
	require.Equal(t, vesting.GetAccountNumber(), acc.GetAccountNumber())
	require.Equal(t, coins(v0_7_5_1.GenesisVestingAllocation), acc.OriginalVesting, "exactly the genesis allocation is locked")
	require.Equal(t, coins(tokens(150)), app.BankKeeper.SpendableCoins(ctx, addr), "only funds above the allocation are spendable")

	// Funds above the allocation can be sent; locked funds cannot, directly or
	// through an authz grantee.
	require.NoError(t, app.BankKeeper.SendCoins(ctx, addr, other, coins(tokens(150))))
	require.True(t, app.BankKeeper.SpendableCoins(ctx, addr).IsZero())
	require.Error(t, app.BankKeeper.SendCoins(ctx, addr, other, coins(math.OneInt())))
	require.NoError(t, app.AuthzKeeper.SaveGrant(ctx, grantee, addr, authz.NewGenericAuthorization(sdk.MsgTypeURL(&banktypes.MsgSend{})), nil))
	_, err = app.AuthzKeeper.DispatchActions(ctx, grantee, []sdk.Msg{banktypes.NewMsgSend(addr, other, coins(math.OneInt()))})
	require.Error(t, err)

	// Locked funds can be delegated, directly and through an authz grantee.
	_, err = app.StakingKeeper.Delegate(ctx, addr, tokens(1_000), stakingtypes.Unbonded, validator, true)
	require.NoError(t, err)
	require.NoError(t, app.AuthzKeeper.SaveGrant(ctx, grantee, addr, authz.NewGenericAuthorization(sdk.MsgTypeURL(&stakingtypes.MsgDelegate{})), nil))
	_, err = app.AuthzKeeper.DispatchActions(ctx, grantee, []sdk.Msg{
		stakingtypes.NewMsgDelegate(addrStr, valAddr, sdk.NewCoin(bondDenom, tokens(1_000))),
	})
	require.NoError(t, err)

	bonded, err := app.StakingKeeper.GetDelegatorBonded(ctx, addr)
	require.NoError(t, err)
	require.Equal(t, tokens(2_010), bonded)
	require.True(t, app.BankKeeper.SpendableCoins(ctx, addr).IsZero(), "delegating does not free locked funds")

	// Funds received later are spendable.
	require.NoError(t, app.BankKeeper.MintCoins(ctx, minttypes.ModuleName, coins(tokens(5))))
	require.NoError(t, app.BankKeeper.SendCoinsFromModuleToAccount(ctx, minttypes.ModuleName, addr, coins(tokens(5))))
	require.Equal(t, coins(tokens(5)), app.BankKeeper.SpendableCoins(ctx, addr))

	// Locking again is a no-op.
	require.NoError(t, v0_7_5_1.LockAccountPermanently(ctx, keepers(app), address, v0_7_5_1.GenesisVestingAllocation))

	lockBelowAllocation(t, app, ctx)
}

// lockBelowAllocation covers the testnet case: the account sent a few tokens
// before the upgrade, so it holds less than the allocation and nothing is
// spendable. It runs on the app of TestLockAccountPermanently, since the EVM
// configuration allows a single app per test process.
func lockBelowAllocation(t *testing.T, app *evmd.EVMD, ctx sdk.Context) {
	t.Helper()
	address := v0_7_5_1.PermanentlyLockedAccounts["infinite_421018001-1"]
	_, bz, err := bech32.DecodeAndConvert(address)
	require.NoError(t, err)
	addr := sdk.AccAddress(bz)
	bondDenom, err := app.StakingKeeper.BondDenom(ctx)
	require.NoError(t, err)
	coins := func(amount math.Int) sdk.Coins { return sdk.NewCoins(sdk.NewCoin(bondDenom, amount)) }

	funds := v0_7_5_1.GenesisVestingAllocation.Sub(math.NewIntWithDecimal(2, 18))
	app.AccountKeeper.SetAccount(ctx, app.AccountKeeper.NewAccountWithAddress(ctx, addr))
	require.NoError(t, app.BankKeeper.MintCoins(ctx, minttypes.ModuleName, coins(funds.AddRaw(3))))
	require.NoError(t, app.BankKeeper.SendCoinsFromModuleToAccount(ctx, minttypes.ModuleName, addr, coins(funds)))

	require.NoError(t, v0_7_5_1.LockAccountPermanently(ctx, keepers(app), address, v0_7_5_1.GenesisVestingAllocation))
	require.True(t, app.BankKeeper.SpendableCoins(ctx, addr).IsZero())
	require.Error(t, app.BankKeeper.SendCoins(ctx, addr, sdk.AccAddress([]byte("other_account_______")), coins(math.OneInt())))
}

func TestPermanentlyLockedAccountsAreValidAddresses(t *testing.T) {
	for chainID, address := range v0_7_5_1.PermanentlyLockedAccounts {
		hrp, bz, err := bech32.DecodeAndConvert(address)
		require.NoError(t, err, chainID)
		require.Equal(t, "infinite", hrp, chainID)
		require.Len(t, bz, 20, chainID)
	}
}

func mustValAddress(t *testing.T, valAddr string) sdk.ValAddress {
	t.Helper()
	_, bz, err := bech32.DecodeAndConvert(valAddr)
	require.NoError(t, err)
	return sdk.ValAddress(bz)
}

func keepers(app *evmd.EVMD) upgrades.Keepers {
	return upgrades.Keepers{AccountKeeper: app.AccountKeeper, BankKeeper: app.BankKeeper, StakingKeeper: app.StakingKeeper}
}
