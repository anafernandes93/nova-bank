package server

import (
    "net/http"
    "time"

    "nova-bank/internal/storage"

    "github.com/gin-gonic/gin"
)

type Server struct {
    router *gin.Engine
    store  storage.Store
}

func NewServer(store storage.Store) *Server {
    r := gin.Default()

    s := &Server{
        router: r,
        store:  store,
    }
    s.registerRoutes()

    return s
}

func (s *Server) Start(addr string) error {
    return s.router.Run(addr)
}

func (s *Server) registerRoutes() {
    api := s.router.Group("/api")
    {
        api.GET("/health", s.handleHealth)

        api.POST("/accounts", s.handleCreateAccount)
        api.GET("/accounts", s.handleListAccounts)
        api.GET("/accounts/:id", s.handleGetAccount)

        api.POST("/transactions", s.handleCreateTransaction)
        api.GET("/accounts/:id/transactions", s.handleListTransactions)
    }
}

// ---- Request payloads ----

type createAccountRequest struct {
    Name string `json:"name" binding:"required"`
}

type createTransactionRequest struct {
    AccountID   string `json:"account_id" binding:"required"`
    Type        string `json:"type" binding:"required"`   // deposit | withdrawal
    Amount      int64  `json:"amount" binding:"required"` // pence, must be > 0
    Description string `json:"description"`
}

// ---- Handlers ----

func (s *Server) handleHealth(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "status": "ok",
        "time":   time.Now().UTC(),
    })
}

func (s *Server) handleCreateAccount(c *gin.Context) {
    var req createAccountRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        badRequest(c, "invalid request body")
        return
    }

    account, err := s.store.CreateAccount(req.Name)
    if err != nil {
        internalError(c, "could not create account")
        return
    }

    c.JSON(http.StatusCreated, account)
}

func (s *Server) handleListAccounts(c *gin.Context) {
    accounts, err := s.store.ListAccounts()
    if err != nil {
        internalError(c, "could not list accounts")
        return
    }

    c.JSON(http.StatusOK, accounts)
}

func (s *Server) handleGetAccount(c *gin.Context) {
    accountID := c.Param("id")

    account, err := s.store.GetAccount(accountID)
    if err != nil {
        if err == storage.ErrNotFound {
            notFound(c, "account not found")
            return
        }
        internalError(c, "could not fetch account")
        return
    }

    c.JSON(http.StatusOK, account)
}

func (s *Server) handleCreateTransaction(c *gin.Context) {
    var req createTransactionRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        badRequest(c, "invalid request body")
        return
    }

    input := storage.CreateTransactionInput{
        AccountID:   req.AccountID,
        Type:        req.Type,
        Amount:      req.Amount,
        Description: req.Description,
    }

    tx, updatedAccount, err := s.store.CreateTransaction(input)
    if err != nil {
        switch err {
        case storage.ErrNotFound:
            notFound(c, "account not found")
        case storage.ErrInsufficientFunds:
            badRequest(c, "insufficient funds")
        case storage.ErrInvalidType:
            badRequest(c, "invalid transaction type or amount")
        default:
            internalError(c, "could not create transaction")
        }
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "transaction": tx,
        "account":     updatedAccount,
    })
}

func (s *Server) handleListTransactions(c *gin.Context) {
    accountID := c.Param("id")

    txs, err := s.store.ListTransactions(accountID)
    if err != nil {
        if err == storage.ErrNotFound {
            notFound(c, "account not found")
        } else {
            internalError(c, "could not list transactions")
        }
        return
    }

    c.JSON(http.StatusOK, txs)
}

// ---- Small helpers for consistent errors ----

func badRequest(c *gin.Context, msg string) {
    c.JSON(http.StatusBadRequest, gin.H{"error": msg})
}

func notFound(c *gin.Context, msg string) {
    c.JSON(http.StatusNotFound, gin.H{"error": msg})
}

func internalError(c *gin.Context, msg string) {
    c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
}
