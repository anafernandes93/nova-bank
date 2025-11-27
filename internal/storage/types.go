package storage

import (
    "errors"
    "time"
)

// Account represents a simple bank account.
// Balance is stored in pence to avoid float rounding issues.
type Account struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    Balance   int64     `json:"balance"`
    CreatedAt time.Time `json:"created_at"`
}

// Transaction represents a deposit or withdrawal.
type Transaction struct {
    ID          string    `json:"id"`
    AccountID   string    `json:"account_id"`
    Type        string    `json:"type"`
    Amount      int64     `json:"amount"`
    Description string    `json:"description"`
    CreatedAt   time.Time `json:"created_at"`
}

// CreateTransactionInput is used to create a new transaction.
type CreateTransactionInput struct {
    AccountID   string
    Type        string
    Amount      int64
    Description string
}

// Store abstracts the persistence layer.
// Swapping in Postgres later only requires a new implementation of this interface.
type Store interface {
    CreateAccount(name string) (Account, error)
    ListAccounts() ([]Account, error)
    GetAccount(id string) (Account, error)

    CreateTransaction(input CreateTransactionInput) (Transaction, Account, error)
    ListTransactions(accountID string) ([]Transaction, error)
}

var (
    ErrNotFound          = errors.New("resource not found")
    ErrInsufficientFunds = errors.New("insufficient funds")
    ErrInvalidType       = errors.New("invalid transaction type")
)
