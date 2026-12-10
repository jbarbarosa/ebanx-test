package banking

import (
	"net/http"
)

func NewServer() *http.ServeMux {
	accounts := []Account{NewAccount(100, 20)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /balance", NewBalanceHandler(accounts))

	return mux
}
