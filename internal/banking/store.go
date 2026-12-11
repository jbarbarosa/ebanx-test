package banking

import "sync"

type AccountStore struct {
	mu       sync.RWMutex
	accounts map[int64]Account
}

func NewAccountStore(accounts []Account) *AccountStore {
	m := make(map[int64]Account, len(accounts))
	for _, acc := range accounts {
		m[acc.id] = acc
	}
	return &AccountStore{accounts: m}
}

func (as *AccountStore) AddAccount(account Account) {
	as.mu.Lock()
	defer as.mu.Unlock()
	as.accounts[account.id] = account
}

func (as *AccountStore) FindAccountByID(id int64) (Account, bool) {
	as.mu.RLock()
	defer as.mu.RUnlock()
	acc, found := as.accounts[id]
	return acc, found
}

func (as *AccountStore) UpdateBalance(id int64, newBalance Cents) {
	as.mu.Lock()
	defer as.mu.Unlock()
	if acc, found := as.accounts[id]; found {
		acc.balanceCents = newBalance
		as.accounts[id] = acc
	}
}

func (as *AccountStore) Reset() {
	as.mu.Lock()
	defer as.mu.Unlock()
	clear(as.accounts)
}
