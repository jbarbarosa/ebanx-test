package banking

import "net/http"

func NewBalanceHandler(accounts []Account) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}
}
