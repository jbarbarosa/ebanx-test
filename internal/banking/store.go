package banking

import "sync"

type AccountStore struct {
	mu       sync.RWMutex
	accounts []Account
}

func NewAccountStore(accounts []Account) *AccountStore {
	return &AccountStore{accounts: accounts}
}

func (as *AccountStore) AddAccount(account Account) []Account {
	as.mu.Lock()
	defer as.mu.Unlock()
	as.accounts = append(as.accounts, account)
	return as.accounts
}

func (as *AccountStore) FindAccountByID(id int64) (Account, bool) {
	for _, acc := range as.accounts {
		if acc.id == id {
			return acc, true
		}
	}
	return Account{}, false
}

func (as *AccountStore) UpsertAccount(account Account) Account {
	for i := range as.accounts {
		if as.accounts[i].id == account.id {
			as.mu.Lock()
			defer as.mu.Unlock()
			as.accounts[i] = account
			return account
		}
	}
	as.AddAccount(account)
	return account
}
