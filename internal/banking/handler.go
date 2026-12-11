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
		var event Event
		if err := json.UnmarshalRead(r.Body, &event, json.RejectUnknownMembers(true)); err != nil {
			slog.Error("failed to parse request body", "error", err.Error())
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		slog.Info("event request",
			slog.String("type", string(event.Type)),
			slog.Int64("origin", event.Origin),
			slog.Int64("destination", event.Destination),
			slog.Int64("amount", event.Amount))

		if event.Amount <= 0 {
			http.Error(w, "amount must be greater than zero", http.StatusBadRequest)
			return
		}
		amount := CentsFromBase(event.Amount)

		switch event.Type {
		case EventDeposit:
			to := AccountToResponse(Deposit(store, event.Destination, amount))
			writeJSON(w, http.StatusCreated, EventResponse{Destination: &to})
		case EventWithdraw:
			acc, err := Withdraw(store, event.Origin, amount)
			if err != nil {
				writeNotFound(w)
				return
			}
			from := AccountToResponse(acc)
			writeJSON(w, http.StatusCreated, EventResponse{Origin: &from})
		case EventTransfer:
			t, err := Transfer(store, event.Origin, event.Destination, amount)
			if err != nil {
				writeNotFound(w)
				return
			}
			from, to := AccountToResponse(t.FromAccount), AccountToResponse(t.ToAccount)
			writeJSON(w, http.StatusCreated, EventResponse{Origin: &from, Destination: &to})
		default:
			http.Error(w, fmt.Sprintf("unknown event type: %q", event.Type), http.StatusBadRequest)
		}
	}
}

type EventResponse struct {
	Origin      *AccountResponse `json:"origin,omitzero"`
	Destination *AccountResponse `json:"destination,omitzero"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.MarshalWrite(w, v); err != nil {
		slog.Error("failed to encode response body", "error", err.Error())
	}
}

func writeNotFound(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte("0"))
}
