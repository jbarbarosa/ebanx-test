package banking_test

import (
	"ebanx/internal/banking"
	"testing"
)

func TestCentsConversion(t *testing.T) {
	for _, scenario := range []struct {
		name  string
		base  int64
		cents banking.Cents
	}{
		{name: "zero", base: 0, cents: 0},
		{name: "positive amount", base: 10, cents: 1000},
		{name: "negative amount", base: -15, cents: -1500},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			if got := banking.CentsFromBase(scenario.base); got != scenario.cents {
				t.Fatalf("CentsFromBase(%d): expected %d, got %d", scenario.base, scenario.cents, got)
			}
			if got := banking.BaseFromCents(scenario.cents); got != scenario.base {
				t.Fatalf("BaseFromCents(%d): expected %d, got %d", scenario.cents, scenario.base, got)
			}
		})
	}
}

func TestAccountBalance(t *testing.T) {
	t.Run("account keeps its balance in cents", func(t *testing.T) {
		if balance := banking.NewAccount(1, 1050).BalanceCents(); balance != 1050 {
			t.Fatalf("expected balance to be 1050 cents, got %d", balance)
		}
	})
}
