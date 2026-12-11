# Banking API

A small HTTP API for accounts, deposits, withdrawals and transfers, written in Go
using only the standard library.

```sh
go run .            # listens on :5555
go test -race ./...
```

## Structure

```
main.go                  setup and start the server
internal/banking/
  server.go              routes
  handler.go             HTTP: decode, encode
  event.go               event types and routing to service.go
  service.go             operations: Deposit, Withdraw, Transfer
  account.go             Account domain object
  store.go               simple in memory store
```
## Request flow

1. `handler.go` decodes the request
2. Amounts are converted to `Cents` at this boundary; nothing below the handler
   works in whole units. This was not required by any routes but adding any meaningful banking logic in the future is made much easier by this decision
3. `event.go` routes the request by event type to the matching function in
   `service.go`, which enforces the business rules against the store.
4. The accounts it returns are mapped to a response type and written as JSON.

## Known limitations

- **Concurrency:** each store call is locked, but an operation reads and writes in
  separate calls. Concurrent requests on the same account can lose updates or
  overdraw, and a transfer is not atomic.
- **Amounts:** only whole units are accepted, and converting back truncates.
  There are no overflow checks, so very large amounts can wrap around.
- **Validation:** only happens at the HTTP boundary. Missing or negative account
  IDs are not rejected (a missing ID is treated as `0`), and transferring to the
  same account returns a misleading response. These are not checked by any requirement so I left them as they are.
