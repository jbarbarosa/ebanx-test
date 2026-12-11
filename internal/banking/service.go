package banking

import "errors"

var ErrWithdrawAccountNotExist = errors.New("the account does not exist for withdrawal")

func Deposit(store *AccountStore, accountID int64, amount int64) Account {
	account, found := store.FindAccountByID(accountID)
	if found {
		account = account.AddBalance(CentsFromBase(amount))
		store.UpdateBalance(account.id, account.balanceCents)
	} else {
		account = NewAccount(accountID, amount)
		store.AddAccount(account)
	}

	return account
}

func Withdraw(store *AccountStore, accountID, amount int64) (Account, error) {
	account, found := store.FindAccountByID(accountID)
	if !found {
		return account, ErrWithdrawAccountNotExist
	}
	account = account.SubtractBalance(CentsFromBase(amount))
	store.UpdateBalance(accountID, account.BalanceCents())
	return account, nil
}
