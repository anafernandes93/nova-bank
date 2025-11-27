package storage

import (
    "sync"
    "testing"
)

// Test that a newly created account has the right name and starts at zero balance.
func TestCreateAccount_InitialState(t *testing.T) {
    store := NewMemoryStore()

    acc, err := store.CreateAccount("Ana's Savings")
    if err != nil {
        t.Fatalf("CreateAccount returned error: %v", err)
    }

    if acc.Name != "Ana's Savings" {
        t.Errorf("expected name %q, got %q", "Ana's Savings", acc.Name)
    }

    if acc.Balance != 0 {
        t.Errorf("expected initial balance 0, got %d", acc.Balance)
    }

    if acc.ID == "" {
        t.Errorf("expected non-empty ID")
    }
}

// Test that a deposit updates the balance and transaction list correctly.
func TestCreateTransaction_Deposit(t *testing.T) {
    store := NewMemoryStore()

    acc, err := store.CreateAccount("Test Account")
    if err != nil {
        t.Fatalf("CreateAccount error: %v", err)
    }

    input := CreateTransactionInput{
        AccountID:   acc.ID,
        Type:        "deposit",
        Amount:      10_000, // £100.00 in pence
        Description: "Initial deposit",
    }

    tx, updatedAcc, err := store.CreateTransaction(input)
    if err != nil {
        t.Fatalf("CreateTransaction (deposit) error: %v", err)
    }

    if tx.Amount != input.Amount {
        t.Errorf("expected tx amount %d, got %d", input.Amount, tx.Amount)
    }

    if updatedAcc.Balance != 10_000 {
        t.Errorf("expected balance 10000, got %d", updatedAcc.Balance)
    }

    // Check that ListTransactions returns this transaction
    txs, err := store.ListTransactions(acc.ID)
    if err != nil {
        t.Fatalf("ListTransactions error: %v", err)
    }
    if len(txs) != 1 {
        t.Fatalf("expected 1 transaction, got %d", len(txs))
    }
    if txs[0].ID != tx.ID {
        t.Errorf("expected stored tx ID %q, got %q", tx.ID, txs[0].ID)
    }
}

// Test that a withdrawal is blocked when funds are insufficient.
func TestCreateTransaction_InsufficientFunds(t *testing.T) {
    store := NewMemoryStore()

    acc, err := store.CreateAccount("Test Account")
    if err != nil {
        t.Fatalf("CreateAccount error: %v", err)
    }

    input := CreateTransactionInput{
        AccountID:   acc.ID,
        Type:        "withdrawal",
        Amount:      1, // 1p, but balance is 0
        Description: "Should fail",
    }

    _, _, err = store.CreateTransaction(input)
    if err == nil {
        t.Fatalf("expected error, got nil")
    }
    if err != ErrInsufficientFunds {
        t.Fatalf("expected ErrInsufficientFunds, got %v", err)
    }
}

// Test that transactions for a non-existent account return ErrNotFound.
func TestListTransactions_AccountNotFound(t *testing.T) {
    store := NewMemoryStore()

    _, err := store.ListTransactions("does-not-exist")
    if err == nil {
        t.Fatalf("expected error, got nil")
    }
    if err != ErrNotFound {
        t.Fatalf("expected ErrNotFound, got %v", err)
    }
}

// Show that MemoryStore behaves correctly under concurrent access.
func TestMemoryStore_ConcurrentDeposits(t *testing.T) {
    store := NewMemoryStore()

    acc, err := store.CreateAccount("Concurrent Account")
    if err != nil {
        t.Fatalf("CreateAccount error: %v", err)
    }

    const (
        goroutines  = 20
        depositEach = 1_000 // £10.00 in pence
    )

    var wg sync.WaitGroup
    wg.Add(goroutines)

    for i := 0; i < goroutines; i++ {
        go func() {
            defer wg.Done()
            _, _, err := store.CreateTransaction(CreateTransactionInput{
                AccountID:   acc.ID,
                Type:        "deposit",
                Amount:      depositEach,
                Description: "Concurrent deposit",
            })
            if err != nil {
                t.Errorf("CreateTransaction error in goroutine: %v", err)
            }
        }()
    }

    wg.Wait()

    updatedAcc, err := store.GetAccount(acc.ID)
    if err != nil {
        t.Fatalf("GetAccount error: %v", err)
    }

    expected := int64(goroutines * depositEach)
    if updatedAcc.Balance != expected {
        t.Errorf("expected balance %d, got %d", expected, updatedAcc.Balance)
    }
}
