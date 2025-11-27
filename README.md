# Nova Bank API (Go + Gin)

Nova Bank is a small banking backend written in Go, built to demonstrate how I design and structure HTTP APIs, domain models and storage layers.

The API supports:

- Creating accounts
- Recording deposits and withdrawals
- Listing transactions for an account
- Basic health check

It uses an in-memory store behind an interface, so the persistence layer can be swapped out (e.g. for Postgres) without changing the HTTP handlers.

---

## Tech stack

- **Language:** Go (1.21+)
- **Web framework:** Gin
- **ID generation:** github.com/google/uuid
- **Storage:** In-memory store implementing a `Store` interface
- **Style:** Simple layered approach (`cmd`, `internal/server`, `internal/storage`)

---

## Architecture & structure

```text
nova-bank/
  cmd/
    api/
      main.go           # Application entrypoint
  internal/
    server/
      server.go         # HTTP server, routes, handlers, error helpers
      server_test.go    # Basic HTTP handler tests
    storage/
      types.go          # Domain models, Store interface, domain errors
      memory.go         # In-memory Store implementation (MemoryStore)
      memory_test.go    # Unit tests for business logic
  go.mod
  README.md
```

---

## Running the service

### Prerequisites

- Go 1.21+ installed
- Git installed

### Steps

```bash
go mod tidy
go run ./cmd/api
```

The API will start on `http://localhost:8080`.

---

## Example requests (curl)

Health check:

```bash
curl http://localhost:8080/api/health
```

Create an account:

```bash
curl -X POST http://localhost:8080/api/accounts   -H "Content-Type: application/json"   -d '{"name": "Ana'''s Savings"}'
```

Create a deposit for an account (replace ACCOUNT_ID with the id from the create account response):

```bash
curl -X POST http://localhost:8080/api/transactions   -H "Content-Type: application/json"   -d '{
    "account_id": "ACCOUNT_ID",
    "type": "deposit",
    "amount": 25000,
    "description": "Initial deposit"
  }'
```

List accounts:

```bash
curl http://localhost:8080/api/accounts
```

List transactions for an account:

```bash
curl http://localhost:8080/api/accounts/ACCOUNT_ID/transactions
```

---

## Testing

This project includes unit tests for the core business logic in the in-memory store and a couple of basic HTTP tests for the API layer.

The tests cover:

- Creating accounts (initial balance = 0, IDs set, names preserved)
- Deposits:
  - Balance updates correctly
  - Transactions are persisted and returned from `ListTransactions`
- Withdrawals:
  - Withdrawals that would make the balance negative are rejected with `ErrInsufficientFunds`
- Lookup errors:
  - Listing transactions for a non-existent account returns `ErrNotFound`
- Concurrency:
  - A small stress test that performs multiple concurrent deposits against the same account to verify that `MemoryStore` behaves correctly under concurrent access and that the final balance is consistent.
- HTTP layer:
  - `/api/health` returns a 200 response with `status: "ok"`.
  - A simple flow that creates an account via the API and then lists accounts.

Run all tests with:

```bash
go test ./...
```

These tests focus on the business rules, the safety of balance updates, and a thin slice of the HTTP layer, which are the most important parts of a small banking-style service.
