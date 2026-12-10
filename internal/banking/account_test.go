package banking_test

import (
	"ebanx/internal/banking"
	"testing"
)

func TestAccountBalance(t *testing.T) {
	t.Run("account is created with balance represented as cents", func(t *testing.T) {
		for _, scenario := range []struct {
			name     string
			entry    float64
			expected int64
		}{
			{
				name:     "balance of zero should be zero",
				entry:    0,
				expected: 0,
			},
			{
				name:     "positive integer should get multiplied",
				entry:    10,
				expected: 1000,
			},
			{
				name:     "positive float should get multiplied",
				entry:    15.5,
				expected: 1550,
			},
		} {
			balance := banking.NewAccount(1, scenario.entry).BalanceCents()
			if balance != scenario.expected {
				t.Fatalf("expected balance to be 0, got %d", balance)
			}
		}
	})
}

func TestFindAccount(t *testing.T) {
	t.Run("does not find a non-existent account", func(t *testing.T) {
		acc, found := banking.FindAccountbyID([]banking.Account{}, 1)
		if found {
			t.Fatalf("should not have found an account with id 1, but found %v", acc)
		}
	})

	t.Run("finds existing account", func(t *testing.T) {
		accounts := []banking.Account{banking.NewAccount(1, 20)}
		account, found := banking.FindAccountbyID(accounts, 1)
		if !found {
			t.Fatalf("should have found an account with id 1, but found nothing")
		}

		if id := account.ID(); id != 1 {
			t.Fatalf("should have found an account of id 1, found %d", id)
		}

		if balance := account.BalanceToDisplay(); balance != "20" {
			t.Fatalf("should have found an account of balance 20, found %s", balance)
		}
	})
}
