package repository

import "github.com/shopspring/decimal"

// onlinePrincipalSpent attributes a debit against the pre-debit wallet.
// Unverified funds are spent first; overdraft never creates paid principal.
func onlinePrincipalSpent(balance, principal, debit decimal.Decimal) decimal.Decimal {
	available := decimal.Max(balance, decimal.Zero)
	paid := decimal.Min(decimal.Max(principal, decimal.Zero), available)
	return decimal.Min(paid, decimal.Max(decimal.Zero, debit.Sub(available.Sub(paid))))
}
