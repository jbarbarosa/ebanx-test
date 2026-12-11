package banking

import (
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
)

func NewBalanceHandler(store *AccountStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.URL.Query().Get("account_id"), 10, 64)
		if err != nil {
			slog.Warn("failed to parse account_id", slog.Any("error", err))
			http.Error(w, "invalid account_id", http.StatusBadRequest)
			return
		}
		slog.Info("balance request", slog.Int64("accountID", id))

		account, found := store.FindAccountByID(id)
		if !found {
			writeNotFound(w)
			return
		}
		writeJSON(w, http.StatusOK, BaseFromCents(account.BalanceCents()))
	}
}

type EventRequest struct {
	Type        EventType `json:"type"`
	Destination int64     `json:"destination,string"`
	Origin      int64     `json:"origin,string"`
	Amount      int64     `json:"amount"`
}

type EventResponse struct {
	Origin      *AccountResponse `json:"origin,omitzero"`
	Destination *AccountResponse `json:"destination,omitzero"`
}

type AccountResponse struct {
	ID      int64 `json:"id,string"`
	Balance int64 `json:"balance"`
}

func accountToResponse(account *Account) *AccountResponse {
	if account == nil {
		return nil
	}
	return &AccountResponse{ID: account.id, Balance: BaseFromCents(account.BalanceCents())}
}

func NewResetHandler(store *AccountStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		store.Reset()
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}
}

func NewEventHandler(store *AccountStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req EventRequest
		if err := json.UnmarshalRead(r.Body, &req, json.RejectUnknownMembers(true)); err != nil {
			slog.Warn("failed to parse request body", slog.Any("error", err))
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		slog.Info("event request",
			slog.String("type", string(req.Type)),
			slog.Int64("origin", req.Origin),
			slog.Int64("destination", req.Destination),
			slog.Int64("amount", req.Amount))

		if req.Amount <= 0 {
			http.Error(w, "amount must be greater than zero", http.StatusBadRequest)
			return
		}

		result, err := processEvent(store, req, CentsFromBase(req.Amount))
		switch {
		case errors.Is(err, ErrUnknownEventType):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case err != nil:
			writeNotFound(w)
		default:
			writeJSON(w, http.StatusCreated, EventResponse{
				Origin:      accountToResponse(result.Origin),
				Destination: accountToResponse(result.Destination),
			})
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.MarshalWrite(w, v); err != nil {
		slog.Error("failed to encode response body", slog.Any("error", err))
	}
}

func writeNotFound(w http.ResponseWriter) {
	writeJSON(w, http.StatusNotFound, 0)
}
