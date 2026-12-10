package banking

import (
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"os"
	"strconv"
)

func NewBalanceHandler(accounts []Account) http.HandlerFunc {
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

		account, found := FindAccountbyID(accounts, id)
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
	Destination string  `json:"destination"`
	Amount      float64 `json:"amount"`
}

type Destination struct {
	ID      string `json:"id"`
	Balance int64  `json:"balance"`
}

func NewEventHandler(accounts []Account) http.HandlerFunc {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var event Event

		err := json.UnmarshalRead(r.Body, &event, json.RejectUnknownMembers(true))
		if err != nil {
			slog.Error("failed to parse request body", "error", err.Error())
		} else {
			slog.Info("balance request", slog.String("accountID", event.Destination), slog.Float64("amount", event.Amount))
		}

		response := map[string]any{"destination": Destination{ID: event.Destination, Balance: int64(event.Amount)}}
		j, err := json.Marshal(response)
		if err != nil {
			slog.Error("failed to parse response body", "error", err.Error())
		}

		w.WriteHeader(http.StatusCreated)
		w.Write(j)
	}
}
