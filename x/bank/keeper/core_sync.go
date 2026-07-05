package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/x/bank/types"
)

// SetBalanceBypass sets the balance for an account, bypassing bank hooks
// This is used by the core module to update bank balances without triggering
// the hooks again (which would cause infinite recursion)
func (k BaseSendKeeper) SetBalanceBypass(ctx context.Context, addr sdk.AccAddress, balance sdk.Coin) error {
	// Use WithBypassBankHooks to prevent hooks from being called
	ctxWithBypass := types.WithBypassBankHooks(ctx)
	return k.UncheckedSetBalance(ctxWithBypass, addr, balance)
}
