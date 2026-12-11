package banking_test

import (
	"ebanx/internal/banking"
	"testing"
)

func TestStore_FindAccount(t *testing.T) {
	t.Run("does not find a non-existent account", func(t *testing.T) {
		var id int64 = 1
		store := banking.NewAccountStore([]banking.Account{banking.NewAccount(id, 10000)})
		acc, found := store.FindAccountByID(id + 1)
		if found {
			t.Fatalf("should not have found an account with id 1, but found %v", acc)
		}
	})

	t.Run("finds existing account", func(t *testing.T) {
		var id int64 = 1
		store := banking.NewAccountStore([]banking.Account{banking.NewAccount(id, 10000)})
		account, found := store.FindAccountByID(id)
		if !found {
			t.Fatalf("should have found an account with id 1, but found nothing")
		}

		if id := account.ID(); id != 1 {
			t.Fatalf("should have found an account of id 1, found %d", id)
		}

		if balance := account.BalanceCents(); balance != 10000 {
			t.Fatalf("should have found an account of balance 10000, found %v", balance)
		}
	})
}
