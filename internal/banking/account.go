package banking

import "fmt"

const multiplier = 100

type Account struct {
	id           int64
	balanceCents int64
}

func NewAccount(id int64, balance float64) Account {
	return Account{id, int64(balance * multiplier)}
}

func (a Account) BalanceCents() int64 {
	return a.balanceCents
}

func (a Account) ID() int64 {
	return a.id
}

func (a Account) BalanceToDisplay() string {
	balance := a.balanceCents / multiplier
	return fmt.Sprintf("%d", balance)
}

func (a Account) AddBalance(cents int64) Account {
	a.balanceCents = a.BalanceCents() + cents
	return a
}
