package main

import (
	"ebanx/internal/banking"
	"log"
	"net/http"
)

func main() {
	mux := banking.NewServer()
	log.Fatal(http.ListenAndServe(":5555", mux))
}
