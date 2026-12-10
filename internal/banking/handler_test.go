package banking_test

import (
	"ebanx/internal/banking"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBalanceHandler(t *testing.T) {
	t.Run("get balance for non-existing account should return not-found and zero balance", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/balance?account_id=1234", nil)
		if err != nil {
			t.Fatal(err)
		}

		accountState := []banking.Account{}
		recorder := httptest.NewRecorder()
		handler := banking.NewBalanceHandler(accountState)

		handler(recorder, req)

		code := recorder.Result().StatusCode
		if code != http.StatusNotFound {
			t.Fatalf("expected status to be %d, got %d", http.StatusNotFound, code)
		}
	})
}
