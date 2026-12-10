package banking

import (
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

		var account Account
		var found bool
		for _, acc := range accounts {
			if acc.id == id {
				found = true
				account = acc
				break
			}
		}
		if found {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(account.BalanceToDisplay()))
		} else {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("0"))
		}
	}
}
