package banking_test

import (
	"ebanx/internal/banking"
	"testing"
)

func TestDeposit(t *testing.T) {
	accountStore := banking.NewAccountStore([]banking.Account{banking.NewAccount(1234, 20)})
	account := banking.Deposit(accountStore, 1234, 10)

	if account.BalanceCents() != 3000 {
		t.Fatalf("expected account balance to be 3000, was %d", account.BalanceCents())
	}
}
