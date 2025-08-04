package handler

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"tiny-ledger/internal/model"
	"tiny-ledger/internal/service"
)

type TransactionHandler struct {
	ledger *service.LedgerService
}

func NewTransactionHandler(ledger *service.LedgerService) *TransactionHandler {
	return &TransactionHandler{ledger: ledger}
}

func (th *TransactionHandler) RegisterRoutes(router *gin.Engine) {
	router.POST("/transaction", th.CreateTransaction)
	router.GET("/balance", th.GetBalance)
	router.GET("/transactions", th.GetTransactions)
}

func (th *TransactionHandler) CreateTransaction(c *gin.Context) {
	var req model.TransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if !req.Type.IsValid() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid transaction type"})
		return
	}

	if err := th.ledger.AddTransaction(req.Type, req.Amount); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusCreated)
}

func (th *TransactionHandler) GetBalance(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"balance": th.ledger.GetBalance()})
}

func (th *TransactionHandler) GetTransactions(c *gin.Context) {
	c.JSON(http.StatusOK, th.ledger.GetTransactions())
}
