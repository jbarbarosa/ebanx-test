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
