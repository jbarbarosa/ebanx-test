package banking

import (
	"encoding/json/v2"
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
			w.Write([]byte(account.BalanceToDisplay()))
		} else {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("0"))
		}
	}
}

type Event struct {
	Type        string  `json:"type"`
	Destination int64   `json:"destination,string"`
	Amount      float64 `json:"amount"`
}

type Destination struct {
	ID      int64 `json:"id,string"`
	Balance int64 `json:"balance"`
}

func AccountToDestination(account Account) Destination {
	return Destination{ID: account.id, Balance: account.balanceCents / multiplier}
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
			slog.Info("balance request", slog.Int64("accountID", event.Destination), slog.Float64("amount", event.Amount))
		}

		account, found := store.FindAccountByID(event.Destination)
		if found {
			account = account.AddBalance(int64(event.Amount * multiplier))
		} else {
			account = NewAccount(event.Destination, event.Amount)
		}

		store.UpsertAccount(account)
		response := map[string]Destination{"destination": AccountToDestination(account)}
		j, err := json.Marshal(response)
		if err != nil {
			slog.Error("failed to parse response body", "error", err.Error())
		}

		w.WriteHeader(http.StatusCreated)
		w.Write(j)
	}
}
