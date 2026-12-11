package banking

const multiplier = 100

type Cents int64

func CentsFromBase(amount int64) Cents {
	return Cents(amount * multiplier)
}

func BaseFromCents(cents Cents) int64 {
	return int64(cents / multiplier)
}

type Account struct {
	id           int64
	balanceCents Cents
}

func NewAccount(id int64, balance int64) Account {
	return Account{id, CentsFromBase(balance)}
}

func (a Account) BalanceCents() Cents {
	return a.balanceCents
}

func (a Account) ID() int64 {
	return a.id
}

func (a Account) AddBalance(cents Cents) Account {
	a.balanceCents = a.BalanceCents() + cents
	return a
}

func (a Account) SubtractBalance(cents Cents) Account {
	a.balanceCents = a.BalanceCents() - cents
	return a
}
