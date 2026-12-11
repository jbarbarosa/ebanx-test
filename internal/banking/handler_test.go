package banking_test

import (
	"bytes"
	"ebanx/internal/banking"
	"encoding/json/v2"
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

		accountStore := banking.NewAccountStore([]banking.Account{})
		recorder := httptest.NewRecorder()
		handler := banking.NewBalanceHandler(accountStore)

		handler(recorder, req)

		expectedResponse(t, recorder, http.StatusNotFound, "0")
	})

	t.Run("get balance for existing account should return http-ok and the balance", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/balance?account_id=1234", nil)
		if err != nil {
			t.Fatal(err)
		}

		accountStore := banking.NewAccountStore([]banking.Account{banking.NewAccount(1234, 20)})
		recorder := httptest.NewRecorder()
		handler := banking.NewBalanceHandler(accountStore)

		handler(recorder, req)

		expectedResponse(t, recorder, http.StatusOK, "20")
	})
}

func TestEventHandler(t *testing.T) {
	t.Run("a deposit should create an account, when it does not exist, with that balance", func(t *testing.T) {
		payload := map[string]any{"type": "deposit", "destination": "100", "amount": 10}
		j, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}

		req := httptest.NewRequest("POST", "/event", bytes.NewReader(j))
		req.Header.Set("Content-Type", "application/json")

		accountStore := banking.NewAccountStore([]banking.Account{banking.NewAccount(1234, 20)})
		recorder := httptest.NewRecorder()
		handler := banking.NewEventHandler(accountStore)

		handler(recorder, req)

		want := string(`{"destination":{"id":"100","balance":10}}`)
		expectedResponse(t, recorder, http.StatusCreated, want)
		if _, found := accountStore.FindAccountByID(100); !found {
			t.Fatal("expected to find the created account in the store, did not find it")
		}
	})
}

func expectedResponse(t *testing.T,
	rec *httptest.ResponseRecorder,
	statusCode int,
	body string) {
	code := rec.Result().StatusCode
	if code != statusCode {
		t.Fatalf("expected status to be %d, got %d", statusCode, code)
	}

	res, err := io.ReadAll(rec.Result().Body)
	if err != nil {
		t.Fatal("failed reading response body:", err)
	}

	if string(res) != body {
		t.Fatalf("expected response to be %s, was %s", body, string(res))
	}
}
