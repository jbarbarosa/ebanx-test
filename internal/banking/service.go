package banking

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
