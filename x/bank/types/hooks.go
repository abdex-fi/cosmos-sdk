package types

import (
	"context"
	"errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

var _ BankHooks = MultiBankHooks{}

// BankHooks defines the interface for bank module hooks
type BankHooks interface {
	// BeforeSubAddCoins is called before subtracting or adding coins
	BeforeSubAddCoins(ctx context.Context, addr sdk.AccAddress, amt sdk.Coins) error
	// AfterSetBalance is called after setting balance
	AfterSetBalance(ctx context.Context, addr sdk.AccAddress, balance sdk.Coin) error
}

type BankHooksWrapper struct{ BankHooks }

// IsOnePerModuleType implements the depinject.OnePerModuleType interface.
func (BankHooksWrapper) IsOnePerModuleType() {}

// MultiBankHooks combines multiple BankHooks
type MultiBankHooks []BankHooks

// NewMultiBankHooks creates a new MultiBankHooks
func NewMultiBankHooks(hooks ...BankHooks) MultiBankHooks {
	return hooks
}

func (h MultiBankHooks) BeforeSubAddCoins(ctx context.Context, addr sdk.AccAddress, amt sdk.Coins) error {
	var errs error
	for _, hook := range h {
		errs = errors.Join(errs, hook.BeforeSubAddCoins(ctx, addr, amt))
	}
	return errs
}

func (h MultiBankHooks) AfterSetBalance(ctx context.Context, addr sdk.AccAddress, balance sdk.Coin) error {
	var errs error
	for _, hook := range h {
		errs = errors.Join(errs, hook.AfterSetBalance(ctx, addr, balance))
	}
	return errs
}

// Context keys for bypassing hooks
const (
	bypassBankHooksKey = "bypass-bank-hooks"
)

// WithBypassBankHooks returns a context that will skip bank hooks
func WithBypassBankHooks(ctx context.Context) context.Context {
	return sdk.UnwrapSDKContext(ctx).WithValue(bypassBankHooksKey, true)
}

// WithoutBypassBankHooks returns a context that will not skip bank hooks
func WithoutBypassBankHooks(ctx context.Context) context.Context {
	return sdk.UnwrapSDKContext(ctx).WithValue(bypassBankHooksKey, false)
}

// HasBypassBankHooks checks if bank hooks should be skipped
func HasBypassBankHooks(ctx context.Context) bool {
	bypassValue := ctx.Value(bypassBankHooksKey)
	if bypassValue == nil {
		return false
	}
	bypass, isBool := bypassValue.(bool)
	return isBool && bypass
}
