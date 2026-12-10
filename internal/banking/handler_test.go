package banking_test

import (
	"ebanx/internal/banking"
	"io"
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

		res, err := io.ReadAll(recorder.Result().Body)
		if err != nil {
			t.Fatal("failed reading response body:", err)
		}

		if string(res) != "0" {
			t.Fatalf("expected response to be %s, was %s", "0", string(res))
		}
	})

	t.Run("get balance for existing account should return the account and the balance", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/balance?account_id=1234", nil)
		if err != nil {
			t.Fatal(err)
		}

		accountState := []banking.Account{banking.NewAccount(1234, 20)}
		recorder := httptest.NewRecorder()
		handler := banking.NewBalanceHandler(accountState)

		handler(recorder, req)

		code := recorder.Result().StatusCode
		if code != http.StatusOK {
			t.Fatalf("expected status to be %d, got %d", http.StatusNotFound, code)
		}

		res, err := io.ReadAll(recorder.Result().Body)
		if err != nil {
			t.Fatal("failed reading response body:", err)
		}

		if string(res) != "20" {
			t.Fatalf("expected response to be %s, was %s", "20", string(res))
		}
	})
}
