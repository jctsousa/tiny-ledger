package service

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"time"
	"tiny-ledger/internal/model"
)

type LedgerService struct {
	transactions []model.Transaction
	balance      float64
	nextID       int
}

func NewLedgerService() *LedgerService {
	return &LedgerService{
		transactions: []model.Transaction{},
		balance:      0,
		nextID:       1,
	}
}

func (ls *LedgerService) AddTransaction(tType model.TransactionType, amount float64) error {
	if amount <= 0 {
		return gin.Error{
			Err:  http.ErrBodyNotAllowed,
			Type: gin.ErrorTypeBind,
		}
	}

	if tType == model.Withdrawal && amount > ls.balance {
		return gin.Error{
			Err:  http.ErrBodyNotAllowed,
			Type: gin.ErrorTypeBind,
		}
	}

	tx := model.Transaction{
		ID:        ls.nextID,
		Type:      tType,
		Amount:    amount,
		Timestamp: time.Now(),
	}
	ls.transactions = append(ls.transactions, tx)
	ls.nextID++

	if tType == model.Deposit {
		ls.balance += amount
	} else {
		ls.balance -= amount
	}

	return nil
}

func (ls *LedgerService) GetBalance() float64 {
	return ls.balance
}

func (ls *LedgerService) GetTransactions() []model.Transaction {
	return append([]model.Transaction(nil), ls.transactions...)
}
