package banking

import (
	"net/http"
)

func NewServer() *http.ServeMux {
	accounts := []Account{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /balance", NewBalanceHandler(accounts))

	return mux
}
