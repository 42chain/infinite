// Package communitypool_test verifies the community pool of the application,
// held by x/protocolpool: its own module account, continuous funds approved by
// governance, and governance as the only authority that can spend it.
package communitypool_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	tmproto "github.com/cometbft/cometbft/proto/tendermint/types"

	"github.com/cosmos/evm/evmd"
	"github.com/cosmos/evm/testutil/constants"

	"cosmossdk.io/math"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	distrkeeper "github.com/cosmos/cosmos-sdk/x/distribution/keeper"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	protocolpoolkeeper "github.com/cosmos/cosmos-sdk/x/protocolpool/keeper"
	protocolpooltypes "github.com/cosmos/cosmos-sdk/x/protocolpool/types"
)

func TestCommunityPool(t *testing.T) {
	app := evmd.Setup(t, constants.ExampleChainID.ChainID, constants.ExampleChainID.EVMChainID)
	now := time.Now().UTC()
	ctx := app.NewContextLegacy(false, tmproto.Header{Height: 2, ChainID: constants.ExampleChainID.ChainID, Time: now})

	addrStr := func(a sdk.AccAddress) string {
		s, err := app.AccountKeeper.AddressCodec().BytesToString(a)
		require.NoError(t, err)
		return s
	}
	gov := addrStr(authtypes.NewModuleAddress(govtypes.ModuleName))
	stranger := sdk.AccAddress([]byte("stranger____________"))
	recipient := sdk.AccAddress([]byte("fund_recipient______"))
	pool := app.AccountKeeper.GetModuleAddress(protocolpooltypes.ModuleName)
	escrow := app.AccountKeeper.GetModuleAddress(protocolpooltypes.ProtocolPoolEscrowAccount)
	require.NotNil(t, pool, "x/protocolpool has its own module account")
	require.NotNil(t, escrow)

	denom, err := app.StakingKeeper.BondDenom(ctx)
	require.NoError(t, err)
	coins := func(n int64) sdk.Coins { return sdk.NewCoins(sdk.NewInt64Coin(denom, n)) }
	balance := func(a sdk.AccAddress) math.Int { return app.BankKeeper.GetBalance(ctx, a, denom).Amount }

	params, err := app.ProtocolPoolKeeper.Params.Get(ctx)
	require.NoError(t, err)
	params.EnabledDistributionDenoms = []string{denom}
	require.NoError(t, app.ProtocolPoolKeeper.Params.Set(ctx, params))

	pp := protocolpoolkeeper.NewMsgServerImpl(app.ProtocolPoolKeeper)
	distr := distrkeeper.NewMsgServerImpl(app.DistrKeeper)

	require.NoError(t, app.BankKeeper.MintCoins(ctx, minttypes.ModuleName, coins(1_000_000)))
	require.NoError(t, app.BankKeeper.SendCoinsFromModuleToAccount(ctx, minttypes.ModuleName, stranger, coins(1_000_000)))

	t.Run("only governance is the authority", func(t *testing.T) {
		require.Equal(t, gov, app.ProtocolPoolKeeper.GetAuthority())
	})

	t.Run("anyone can fund the pool", func(t *testing.T) {
		_, err := pp.FundCommunityPool(ctx, &protocolpooltypes.MsgFundCommunityPool{Depositor: addrStr(stranger), Amount: coins(10_000)})
		require.NoError(t, err)
		require.Equal(t, math.NewInt(10_000), balance(pool))
	})

	t.Run("x/distribution community pool paths are disabled", func(t *testing.T) {
		_, err := distr.FundCommunityPool(ctx, &distrtypes.MsgFundCommunityPool{Depositor: addrStr(stranger), Amount: coins(1)})
		require.ErrorContains(t, err, "external community pool is enabled")
		_, err = distr.CommunityPoolSpend(ctx, &distrtypes.MsgCommunityPoolSpend{Authority: gov, Recipient: addrStr(stranger), Amount: coins(1)})
		require.ErrorContains(t, err, "external community pool is enabled")
	})

	t.Run("only governance can spend", func(t *testing.T) {
		_, err := pp.CommunityPoolSpend(ctx, &protocolpooltypes.MsgCommunityPoolSpend{Authority: addrStr(stranger), Recipient: addrStr(stranger), Amount: coins(1)})
		require.Error(t, err)
		require.Equal(t, math.NewInt(10_000), balance(pool))

		_, err = pp.CommunityPoolSpend(ctx, &protocolpooltypes.MsgCommunityPoolSpend{Authority: gov, Recipient: addrStr(recipient), Amount: coins(1_000)})
		require.NoError(t, err)
		require.Equal(t, math.NewInt(9_000), balance(pool))
		require.Equal(t, math.NewInt(1_000), balance(recipient))
	})

	t.Run("continuous funds are created only by governance", func(t *testing.T) {
		_, err := pp.CreateContinuousFund(ctx, &protocolpooltypes.MsgCreateContinuousFund{
			Authority: addrStr(stranger), Recipient: addrStr(recipient), Percentage: math.LegacyNewDecWithPrec(25, 2),
		})
		require.Error(t, err)

		_, err = pp.CreateContinuousFund(ctx, &protocolpooltypes.MsgCreateContinuousFund{
			Authority: gov, Recipient: addrStr(recipient), Percentage: math.LegacyNewDecWithPrec(25, 2),
		})
		require.NoError(t, err)
	})

	t.Run("a continuous fund streams its percentage of what reaches the pool", func(t *testing.T) {
		// What x/distribution sends to the escrow every block.
		require.NoError(t, app.BankKeeper.SendCoinsFromAccountToModule(ctx, stranger, protocolpooltypes.ProtocolPoolEscrowAccount, coins(4_000)))
		poolBefore, recipientBefore := balance(pool), balance(recipient)

		require.NoError(t, app.ProtocolPoolKeeper.DistributeFunds(ctx))

		require.Equal(t, recipientBefore.AddRaw(1_000), balance(recipient), "25% to the fund")
		require.Equal(t, poolBefore.AddRaw(3_000), balance(pool), "the rest to the pool")
		require.True(t, balance(escrow).IsZero())
	})

	t.Run("continuous funds are cancelled only by governance", func(t *testing.T) {
		_, err := pp.CancelContinuousFund(ctx, &protocolpooltypes.MsgCancelContinuousFund{Authority: addrStr(stranger), Recipient: addrStr(recipient)})
		require.Error(t, err)

		_, err = pp.CancelContinuousFund(ctx, &protocolpooltypes.MsgCancelContinuousFund{Authority: gov, Recipient: addrStr(recipient)})
		require.NoError(t, err)

		require.NoError(t, app.BankKeeper.SendCoinsFromAccountToModule(ctx, stranger, protocolpooltypes.ProtocolPoolEscrowAccount, coins(4_000)))
		recipientBefore := balance(recipient)
		require.NoError(t, app.ProtocolPoolKeeper.DistributeFunds(ctx))
		require.Equal(t, recipientBefore, balance(recipient), "a cancelled fund receives nothing")
	})

	t.Run("an expired continuous fund stops streaming", func(t *testing.T) {
		expiry := now.Add(time.Hour)
		_, err := pp.CreateContinuousFund(ctx, &protocolpooltypes.MsgCreateContinuousFund{
			Authority: gov, Recipient: addrStr(recipient), Percentage: math.LegacyNewDecWithPrec(10, 2), Expiry: &expiry,
		})
		require.NoError(t, err)

		later := ctx.WithBlockTime(now.Add(2 * time.Hour))
		require.NoError(t, app.BankKeeper.SendCoinsFromAccountToModule(later, stranger, protocolpooltypes.ProtocolPoolEscrowAccount, coins(4_000)))
		recipientBefore := app.BankKeeper.GetBalance(later, recipient, denom).Amount
		require.NoError(t, app.ProtocolPoolKeeper.DistributeFunds(later))
		require.Equal(t, recipientBefore, app.BankKeeper.GetBalance(later, recipient, denom).Amount)
		funds, err := app.ProtocolPoolKeeper.GetAllContinuousFunds(later)
		require.NoError(t, err)
		require.Empty(t, funds)
	})
}
