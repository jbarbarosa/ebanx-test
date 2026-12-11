package banking_test

import (
	"ebanx/internal/banking"
	"errors"
	"testing"
)

func TestDeposit(t *testing.T) {
	t.Run("should add to an existing account's balance", func(t *testing.T) {
		accountStore := newStore()
		account := banking.Deposit(accountStore, 1234, 1000).Destination

		if account.BalanceCents() != 3000 {
			t.Fatalf("expected account balance to be 3000, was %d", account.BalanceCents())
		}
	})

	t.Run("should create an account when the id does not match an existing one", func(t *testing.T) {
		accountStore := newStore()
		account := banking.Deposit(accountStore, 1, 1000).Destination

		if account.ID() != 1 {
			t.Fatalf("expected to find an account with id 1, found %d", account.ID())
		}

		if account.BalanceCents() != 1000 {
			t.Fatalf("expected account balance to be 1000, was %d", account.BalanceCents())
		}
	})
}

func TestWithdraw(t *testing.T) {
	t.Run("should error when the account does not exist", func(t *testing.T) {
		accountStore := newStore()
		_, err := banking.Withdraw(accountStore, 1, 1000)
		if err == nil {
			t.Fatal("expected error, got none")
		}

		if match := errors.Is(err, banking.ErrAccountNotFound); !match {
			t.Fatalf("expected error to match account not found, did not: %v", err)
		}
	})

	t.Run("should deduct from the balance when account exists", func(t *testing.T) {
		accountStore := newStore()
		result, err := banking.Withdraw(accountStore, 1234, 500)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		account := result.Origin

		if account.BalanceCents() != 1500 {
			t.Fatalf("expected balance to match 2000 - 500, got %d", account.BalanceCents())
		}

		if stored, _ := accountStore.FindAccountByID(1234); stored.BalanceCents() != account.BalanceCents() {
			t.Fatalf("expected stored account to match returned balance of %d, was %d", account.BalanceCents(), stored.BalanceCents())
		}
	})

	t.Run("should not allow to withdraw into a negative balance", func(t *testing.T) {
		accountStore := newStore()
		_, err := banking.Withdraw(accountStore, 1234, 2001)
		if err == nil {
			t.Fatal("expected error, got none")
		}

		if !errors.Is(err, banking.ErrNotEnoughBalance) {
			t.Fatalf("expected error to be %v, was %v", banking.ErrNotEnoughBalance, err)
		}

		if stored, _ := accountStore.FindAccountByID(1234); stored.BalanceCents() != 2000 {
			t.Fatalf("expected stored account to hold old balance of %d, was %d", 2000, stored.BalanceCents())
		}
	})
}

func TestTransfer(t *testing.T) {
	t.Run("should fail to transfer-from non-existing account", func(t *testing.T) {
		accountStore := newStore()
		_, err := banking.Transfer(accountStore, 4321, 1234, 10000)
		if err == nil {
			t.Fatal("expected error, got none")
		}

		if match := errors.Is(err, banking.ErrAccountNotFound); !match {
			t.Fatalf("expected error to match account not found, did not: %v", err)
		}
	})

	t.Run("should report not enough balance instead of a missing account", func(t *testing.T) {
		accountStore := newStore()
		_, err := banking.Transfer(accountStore, 1234, 4321, 2001)

		if !errors.Is(err, banking.ErrNotEnoughBalance) {
			t.Fatalf("expected error to be %v, was %v", banking.ErrNotEnoughBalance, err)
		}
	})

	t.Run("should create the trasnfer-to account when it does not exist", func(t *testing.T) {
		accountStore := newStore()
		transferResult, err := banking.Transfer(accountStore, 1234, 4321, 1000)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if transferResult.Destination.ID() != 4321 {
			t.Fatalf("expected transfer to account to be created on transfer with id 4321, was %d", transferResult.Destination.ID())
		}
	})
}

func newStore() *banking.AccountStore {
	return banking.NewAccountStore([]banking.Account{banking.NewAccount(1234, 2000)})
}
