package banking

import (
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
)

func NewBalanceHandler(store *AccountStore) http.HandlerFunc {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		id, err := strconv.ParseInt(r.URL.Query().Get("account_id"), 0, 64)
		if err != nil {
			slog.Error("failed to parse int", "error", err.Error())
		} else {
			slog.Info("balance request", slog.Int64("accountID", id))
		}

		account, found := store.FindAccountByID(id)
		if found {
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, "%v", BaseFromCents(account.BalanceCents()))
		} else {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("0"))
		}
	}
}

type Event struct {
	Type        EventType `json:"type"`
	Destination int64     `json:"destination,string"`
	Origin      int64     `json:"origin,string"`
	Amount      int64     `json:"amount"`
}

type AccountResponse struct {
	ID      int64 `json:"id,string"`
	Balance int64 `json:"balance"`
}

type EventType string

const (
	EventDeposit  EventType = "deposit"
	EventWithdraw EventType = "withdraw"
	EventTransfer EventType = "transfer"
)

func AccountToResponse(account Account) AccountResponse {
	return AccountResponse{ID: account.id, Balance: BaseFromCents(account.BalanceCents())}
}

func NewResetHandler(store *AccountStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		store = NewAccountStore([]Account{})
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}
}

func NewEventHandler(store *AccountStore) http.HandlerFunc {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var event Event

		err := json.UnmarshalRead(r.Body, &event, json.RejectUnknownMembers(true))
		if err != nil {
			slog.Error("failed to parse request body", "error", err.Error())
		} else {
			slog.Info("event request",
				slog.String("type", string(event.Type)),
				slog.Int64("origin", event.Origin),
				slog.Int64("destination", event.Destination),
				slog.Int64("amount", event.Amount))
		}

		switch event.Type {
		case EventDeposit:
			account := Deposit(store, event.Destination, event.Amount)
			response := map[string]AccountResponse{"destination": AccountToResponse(account)}
			j, err := json.Marshal(response)
			if err != nil {
				slog.Error("failed to parse response body", "error", err.Error())
			}

			w.WriteHeader(http.StatusCreated)
			w.Write(j)

		case EventWithdraw:
			account, err := Withdraw(store, event.Origin, event.Amount)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte("0"))
				return
			}
			response := map[string]AccountResponse{"origin": AccountToResponse(account)}
			j, err := json.Marshal(response)
			if err != nil {
				slog.Error("failed to parse response body", "error", err.Error())
			}

			w.WriteHeader(http.StatusCreated)
			w.Write(j)
		case EventTransfer:
			transference, err := Transfer(store, event.Origin, event.Destination, event.Amount)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte("0"))
				return
			}

			response := map[string]any{"origin": AccountToResponse(transference.FromAccount),
				"destination": AccountToResponse(transference.ToAccount)}
			j, err := json.Marshal(response)
			if err != nil {
				slog.Error("failed to parse response body", "error", err.Error())
			}

			w.WriteHeader(http.StatusCreated)
			w.Write(j)
		}
	}
}
