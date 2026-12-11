package main

import (
	"ebanx/internal/banking"
	"log"
	"log/slog"
	"net/http"
	"os"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	mux := banking.NewServer()
	log.Fatal(http.ListenAndServe(":5555", mux))
}
