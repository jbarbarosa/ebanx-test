package banking

import "net/http"

func NewBalanceHandler(accounts []Account) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("0"))
	}
}
