package banking

import (
	"net/http"
)

func NewServer() *http.ServeMux {
	mux := http.NewServeMux()
	store := NewAccountStore([]Account{})
	mux.HandleFunc("GET /balance", NewBalanceHandler(store))
	mux.HandleFunc("POST /event", NewEventHandler(store))
	mux.HandleFunc("POST /reset", NewResetHandler(store))

	return mux
}
