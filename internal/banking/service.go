package banking

import (
	"errors"
	"fmt"
)

var (
	ErrAccountNotFound  = errors.New("account not found")
	ErrNotEnoughBalance = errors.New("not enough balance")
)

type EventResult struct {
	Origin, Destination *Account
}

func Deposit(store *AccountStore, accountID int64, amount Cents) EventResult {
	account, found := store.FindAccountByID(accountID)
	if found {
		account = account.AddBalance(amount)
		store.UpdateBalance(account.id, account.balanceCents)
	} else {
		account = NewAccount(accountID, amount)
		store.AddAccount(account)
	}

	return EventResult{Destination: &account}
}

func Withdraw(store *AccountStore, accountID int64, amount Cents) (EventResult, error) {
	account, found := store.FindAccountByID(accountID)
	if !found {
		return EventResult{}, ErrAccountNotFound
	}

	if account.BalanceCents() < amount {
		return EventResult{}, ErrNotEnoughBalance
	}

	account = account.SubtractBalance(amount)
	store.UpdateBalance(accountID, account.BalanceCents())
	return EventResult{Origin: &account}, nil
}

func Transfer(store *AccountStore, fromAccountID, toAccountID int64, amount Cents) (EventResult, error) {
	from, err := Withdraw(store, fromAccountID, amount)
	if err != nil {
		return EventResult{}, fmt.Errorf("transfer from account %d: %w", fromAccountID, err)
	}
	to := Deposit(store, toAccountID, amount)
	return EventResult{Origin: from.Origin, Destination: to.Destination}, nil
}
