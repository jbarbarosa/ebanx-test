package banking_test

import (
	"bytes"
	"ebanx/internal/banking"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBalanceHandler(t *testing.T) {
	t.Run("get balance for non-existing account should return not-found and zero balance", func(t *testing.T) {
		req := mustBuildRequest("GET", "/balance?account_id=1234", nil)

		accountStore := banking.NewAccountStore([]banking.Account{})
		recorder := httptest.NewRecorder()
		handler := banking.NewBalanceHandler(accountStore)

		handler(recorder, req)

		expectedResponse(t, recorder, http.StatusNotFound, "0")
	})

	t.Run("get balance for existing account should return http-ok and the balance", func(t *testing.T) {
		req := mustBuildRequest("GET", "/balance?account_id=1234", nil)

		accountStore := banking.NewAccountStore([]banking.Account{banking.NewAccount(1234, banking.CentsFromBase(20))})
		recorder := httptest.NewRecorder()
		handler := banking.NewBalanceHandler(accountStore)

		handler(recorder, req)

		expectedResponse(t, recorder, http.StatusOK, "20")
	})

	t.Run("an account_id that is not a plain decimal number should be rejected", func(t *testing.T) {
		for _, query := range []string{"", "account_id=", "account_id=abc", "account_id=0x64", "account_id=1_000"} {
			req := mustBuildRequest("GET", "/balance?"+query, nil)

			accountStore := banking.NewAccountStore([]banking.Account{banking.NewAccount(100, banking.CentsFromBase(20))})
			recorder := httptest.NewRecorder()
			handler := banking.NewBalanceHandler(accountStore)

			handler(recorder, req)

			if code := recorder.Result().StatusCode; code != http.StatusBadRequest {
				t.Fatalf("expected status %d for %q, got %d", http.StatusBadRequest, query, code)
			}
		}
	})
}

func TestEventHandler(t *testing.T) {
	t.Run("a deposit should create an account, when it does not exist, with that balance", func(t *testing.T) {
		j := []byte(`{"type": "deposit", "destination": "100", "amount": 10}`)
		req := mustBuildRequest("POST", "/event", bytes.NewReader(j))

		accountStore := banking.NewAccountStore([]banking.Account{banking.NewAccount(1234, banking.CentsFromBase(20))})
		recorder := httptest.NewRecorder()
		handler := banking.NewEventHandler(accountStore)

		handler(recorder, req)

		want := string(`{"destination":{"id":"100","balance":10}}`)
		expectedResponse(t, recorder, http.StatusCreated, want)
		if _, found := accountStore.FindAccountByID(100); !found {
			t.Fatal("expected to find the created account in the store, did not find it")
		}
	})

	t.Run("a deposit should add to the account when it already exists", func(t *testing.T) {
		j := []byte(`{"type": "deposit", "destination": "1234", "amount": 10}`)
		req := mustBuildRequest("POST", "/event", bytes.NewReader(j))

		accountStore := banking.NewAccountStore([]banking.Account{banking.NewAccount(1234, banking.CentsFromBase(20))})
		recorder := httptest.NewRecorder()
		handler := banking.NewEventHandler(accountStore)

		handler(recorder, req)

		want := string(`{"destination":{"id":"1234","balance":30}}`)
		expectedResponse(t, recorder, http.StatusCreated, want)
		if account, _ := accountStore.FindAccountByID(1234); account.BalanceCents() != 3000 {
			t.Fatalf("expected to find the account in the store with balance 3000, found %d", account.BalanceCents())
		}
	})

	t.Run("a withdrawal request from a missing account should respond with not-found", func(t *testing.T) {
		j := []byte(`{"type": "withdraw", "origin": "200", "amount": 10}`)
		req := mustBuildRequest("POST", "/event", bytes.NewReader(j))

		response := makeEventRequest(req)

		want := string(`0`)
		expectedResponse(t, response, http.StatusNotFound, want)
	})

	t.Run("a withdrawal request from an existing account should respond with the new balance", func(t *testing.T) {
		j := []byte(`{"type": "withdraw", "origin": "1234", "amount": 10}`)
		req := mustBuildRequest("POST", "/event", bytes.NewReader(j))

		response := makeEventRequest(req)

		want := string(`{"origin":{"id":"1234","balance":10}}`)
		expectedResponse(t, response, http.StatusCreated, want)
	})

	t.Run("a transfer request from a missing account should respond with not-found", func(t *testing.T) {
		j := []byte(`{"type": "transfer", "origin": "300", "amount": 15, "destination": "1234"}`)
		req := mustBuildRequest("POST", "/event", bytes.NewReader(j))

		response := makeEventRequest(req)

		want := string(`0`)
		expectedResponse(t, response, http.StatusNotFound, want)
	})

	t.Run("a transfer request from an existing account should respond with new balance of both accounts", func(t *testing.T) {
		j := []byte(`{"type": "transfer", "origin": "1234", "amount": 15, "destination": "200"}`)
		req := mustBuildRequest("POST", "/event", bytes.NewReader(j))

		response := makeEventRequest(req)

		want := string(`{"origin":{"id":"1234","balance":5},"destination":{"id":"200","balance":15}}`)
		expectedResponse(t, response, http.StatusCreated, want)
	})

	t.Run("a non-positive amount should be rejected for every event type", func(t *testing.T) {
		for _, body := range []string{
			`{"type": "deposit", "destination": "1234", "amount": -10}`,
			`{"type": "withdraw", "origin": "1234", "amount": -10}`,
			`{"type": "transfer", "origin": "1234", "amount": -10, "destination": "200"}`,
			`{"type": "deposit", "destination": "1234", "amount": 0}`,
		} {
			req := mustBuildRequest("POST", "/event", bytes.NewReader([]byte(body)))

			response := makeEventRequest(req)

			if code := response.Result().StatusCode; code != http.StatusBadRequest {
				t.Fatalf("expected status %d for %s, got %d", http.StatusBadRequest, body, code)
			}
		}
	})
}

func TestResetHandler(t *testing.T) {
	t.Run("should wipe the store", func(t *testing.T) {
		req := mustBuildRequest("POST", "/reset", nil)
		accountStore := banking.NewAccountStore([]banking.Account{banking.NewAccount(1234, banking.CentsFromBase(20))})
		recorder := httptest.NewRecorder()
		handler := banking.NewResetHandler(accountStore)

		handler(recorder, req)
		want := "OK"
		expectedResponse(t, recorder, http.StatusOK, want)
		if _, found := accountStore.FindAccountByID(1234); found {
			t.Fatal("expected the store to be empty after reset, but found account 1234")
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

func mustBuildRequest(method, url string, body io.Reader) *http.Request {
	if req, err := http.NewRequest(method, url, body); err != nil {
		panic(err)
	} else {
		req.Header.Set("Content-Type", "application/json")
		return req
	}
}

func makeEventRequest(req *http.Request) *httptest.ResponseRecorder {
	accountStore := banking.NewAccountStore([]banking.Account{banking.NewAccount(1234, banking.CentsFromBase(20))})
	recorder := httptest.NewRecorder()
	handler := banking.NewEventHandler(accountStore)

	handler(recorder, req)
	return recorder
}
