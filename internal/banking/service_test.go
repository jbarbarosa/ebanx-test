package banking_test

import (
	"ebanx/internal/banking"
	"testing"
)

func TestDeposit(t *testing.T) {
	t.Run("should add to an existing account's balance", func(t *testing.T) {
		accountStore := banking.NewAccountStore([]banking.Account{banking.NewAccount(1234, 20)})
		account := banking.Deposit(accountStore, 1234, 10)

		if account.BalanceCents() != 3000 {
			t.Fatalf("expected account balance to be 3000, was %d", account.BalanceCents())
		}
	})

	t.Run("should create an account when the id does not match an existing one", func(t *testing.T) {
		accountStore := banking.NewAccountStore([]banking.Account{banking.NewAccount(1234, 20)})
		account := banking.Deposit(accountStore, 1, 10)

		if account.ID() != 1 {
			t.Fatalf("expected to find an account with id 1, found %d", account.ID())
		}

		if account.BalanceCents() != 1000 {
			t.Fatalf("expected account balance to be 1000, was %d", account.BalanceCents())
		}
	})
}
