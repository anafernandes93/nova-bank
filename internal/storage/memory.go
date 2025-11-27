package storage

import (
    "sync"
    "time"

    "github.com/google/uuid"
)

// MemoryStore is a simple in-memory Store implementation.
// It is concurrency-safe and ideal for demos, tests and local development.
type MemoryStore struct {
    mu           sync.RWMutex
    accounts     map[string]Account
    transactions map[string][]Transaction // keyed by account ID
}

func NewMemoryStore() *MemoryStore {
    return &MemoryStore{
        accounts:     make(map[string]Account),
        transactions: make(map[string][]Transaction),
    }
}

func (s *MemoryStore) CreateAccount(name string) (Account, error) {
    s.mu.Lock()
    defer s.mu.Unlock()

    now := time.Now().UTC()
    id := uuid.NewString()

    account := Account{
        ID:        id,
        Name:      name,
        Balance:   0,
        CreatedAt: now,
    }

    s.accounts[id] = account
    return account, nil
}

func (s *MemoryStore) ListAccounts() ([]Account, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()

    accounts := make([]Account, 0, len(s.accounts))
    for _, acc := range s.accounts {
        accounts = append(accounts, acc)
    }

    return accounts, nil
}

func (s *MemoryStore) GetAccount(id string) (Account, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()

    acc, ok := s.accounts[id]
    if !ok {
        return Account{}, ErrNotFound
    }

    return acc, nil
}

func (s *MemoryStore) CreateTransaction(input CreateTransactionInput) (Transaction, Account, error) {
    s.mu.Lock()
    defer s.mu.Unlock()

    acc, ok := s.accounts[input.AccountID]
    if !ok {
        return Transaction{}, Account{}, ErrNotFound
    }

    if input.Type != "deposit" && input.Type != "withdrawal" {
        return Transaction{}, Account{}, ErrInvalidType
    }
    if input.Amount <= 0 {
        return Transaction{}, Account{}, ErrInvalidType
    }

    switch input.Type {
    case "deposit":
        acc.Balance += input.Amount
    case "withdrawal":
        if acc.Balance < input.Amount {
            return Transaction{}, Account{}, ErrInsufficientFunds
        }
        acc.Balance -= input.Amount
    }

    now := time.Now().UTC()
    tx := Transaction{
        ID:          uuid.NewString(),
        AccountID:   acc.ID,
        Type:        input.Type,
        Amount:      input.Amount,
        Description: input.Description,
        CreatedAt:   now,
    }

    s.accounts[acc.ID] = acc
    s.transactions[acc.ID] = append(s.transactions[acc.ID], tx)

    return tx, acc, nil
}

func (s *MemoryStore) ListTransactions(accountID string) ([]Transaction, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()

    if _, ok := s.accounts[accountID]; !ok {
        return nil, ErrNotFound
    }

    txs := s.transactions[accountID]
    result := make([]Transaction, len(txs))
    copy(result, txs)

    return result, nil
}
