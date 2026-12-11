package banking

import (
	"errors"
	"fmt"
)

var (
	ErrAccountNotFound  = errors.New("account not found")
	ErrNotEnoughBalance = errors.New("not enough balance")
)

func Deposit(store *AccountStore, accountID int64, amount Cents) Account {
	account, found := store.FindAccountByID(accountID)
	if found {
		account = account.AddBalance(amount)
		store.UpdateBalance(account.id, account.balanceCents)
	} else {
		account = NewAccount(accountID, amount)
		store.AddAccount(account)
	}

	return account
}

func Withdraw(store *AccountStore, accountID int64, amount Cents) (Account, error) {
	account, found := store.FindAccountByID(accountID)
	if !found {
		return account, ErrAccountNotFound
	}

	if account.BalanceCents() < amount {
		return account, ErrNotEnoughBalance
	}

	account = account.SubtractBalance(amount)
	store.UpdateBalance(accountID, account.BalanceCents())
	return account, nil
}

type TransferResult struct {
	FromAccount, ToAccount Account
}

func Transfer(store *AccountStore, fromAccountID, toAccountID int64, amount Cents) (TransferResult, error) {
	from, err := Withdraw(store, fromAccountID, amount)
	if err != nil {
		return TransferResult{}, fmt.Errorf("transfer from account %d: %w", fromAccountID, err)
	}
	to := Deposit(store, toAccountID, amount)
	return TransferResult{from, to}, nil
}
