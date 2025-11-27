package server

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "nova-bank/internal/storage"
)

func setupTestServer() *Server {
    store := storage.NewMemoryStore()
    return NewServer(store)
}

func TestHealthEndpoint(t *testing.T) {
    srv := setupTestServer()

    req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
    w := httptest.NewRecorder()

    srv.router.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
    }

    var body map[string]interface{}
    if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
        t.Fatalf("failed to unmarshal response: %v", err)
    }

    if body["status"] != "ok" {
        t.Errorf("expected status 'ok', got %v", body["status"])
    }
}

func TestCreateAccountAndList(t *testing.T) {
    srv := setupTestServer()

    // Create account
    payload := map[string]string{"name": "API Test Account"}
    buf, _ := json.Marshal(payload)

    req := httptest.NewRequest(http.MethodPost, "/api/accounts", bytes.NewReader(buf))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()

    srv.router.ServeHTTP(w, req)

    if w.Code != http.StatusCreated {
        t.Fatalf("expected status %d, got %d", http.StatusCreated, w.Code)
    }

    // List accounts
    listReq := httptest.NewRequest(http.MethodGet, "/api/accounts", nil)
    listW := httptest.NewRecorder()

    srv.router.ServeHTTP(listW, listReq)

    if listW.Code != http.StatusOK {
        t.Fatalf("expected status %d, got %d", http.StatusOK, listW.Code)
    }

    var accounts []map[string]interface{}
    if err := json.Unmarshal(listW.Body.Bytes(), &accounts); err != nil {
        t.Fatalf("failed to unmarshal accounts: %v", err)
    }

    if len(accounts) != 1 {
        t.Fatalf("expected 1 account, got %d", len(accounts))
    }

    if accounts[0]["name"] != "API Test Account" {
        t.Errorf("expected account name %q, got %v", "API Test Account", accounts[0]["name"])
    }
}
