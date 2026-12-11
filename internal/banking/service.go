package banking

func Deposit(store *AccountStore, accountID int64, amount float64) Account {
	account, found := store.FindAccountByID(accountID)
	if found {
		account = account.AddBalance(int64(amount * multiplier))
		store.UpdateBalance(account.id, account.balanceCents)
	} else {
		account = NewAccount(accountID, amount)
		store.AddAccount(account)
	}

	return account
}
