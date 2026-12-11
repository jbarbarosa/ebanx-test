package banking

import "errors"

var ErrWithdrawAccountNotExist = errors.New("the account does not exist for withdrawal")
var ErrTransferAccountNotExist = errors.New("the account to transfer from does not exist")
var ErrNotEnoughBalance = errors.New("the account does not have enough balance")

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
		return account, ErrWithdrawAccountNotExist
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
		return TransferResult{}, ErrTransferAccountNotExist
	}
	to := Deposit(store, toAccountID, amount)
	return TransferResult{from, to}, nil
}
