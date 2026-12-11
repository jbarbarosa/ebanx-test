package banking

import (
	"errors"
	"fmt"
)

type EventType string

const (
	EventDeposit  EventType = "deposit"
	EventWithdraw EventType = "withdraw"
	EventTransfer EventType = "transfer"
)

var ErrUnknownEventType = errors.New("unknown event type")

func processEvent(store *AccountStore, req EventRequest, amount Cents) (EventResult, error) {
	switch req.Type {
	case EventDeposit:
		return Deposit(store, req.Destination, amount), nil
	case EventWithdraw:
		return Withdraw(store, req.Origin, amount)
	case EventTransfer:
		return Transfer(store, req.Origin, req.Destination, amount)
	default:
		return EventResult{}, fmt.Errorf("%w: %q", ErrUnknownEventType, req.Type)
	}
}
