package handler

import (
	"bytes"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"net/http"
	"net/http/httptest"
	"testing"
	"tiny-ledger/internal/model"
	"tiny-ledger/internal/service"
)

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	ledger := service.NewLedgerService()
	h := NewTransactionHandler(ledger)

	r := gin.Default()
	h.RegisterRoutes(r)
	return r
}

func TestCreateTransaction_InvalidRequest(t *testing.T) {
	t.Run("Invalid Body", func(t *testing.T) {
		router := setupRouter()

		body := ""
		b, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/transaction", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()

		router.ServeHTTP(resp, req)

		assert.Equal(t, http.StatusBadRequest, resp.Code)
	})

	t.Run("Invalid Transaction Type", func(t *testing.T) {
		router := setupRouter()

		body := model.TransactionRequest{
			Type:   "Consult",
			Amount: 100,
		}
		b, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/transaction", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()

		router.ServeHTTP(resp, req)

		assert.Equal(t, http.StatusBadRequest, resp.Code)
	})

}

func TestCreateTransaction_Deposit(t *testing.T) {
	router := setupRouter()

	body := model.TransactionRequest{
		Type:   model.Deposit,
		Amount: 100,
	}
	b, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/transaction", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusCreated, resp.Code)
}

func TestCreateTransaction_WithdrawInsufficient(t *testing.T) {
	router := setupRouter()

	body := model.TransactionRequest{
		Type:   model.Withdrawal,
		Amount: 999,
	}
	b, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/transaction", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestGetBalance(t *testing.T) {
	router := setupRouter()

	// Add a deposit first
	body := model.TransactionRequest{
		Type:   model.Deposit,
		Amount: 50,
	}
	b, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/transaction", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	req, _ = http.NewRequest("GET", "/balance", nil)
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var response map[string]float64
	err := json.Unmarshal(resp.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, 50.0, response["balance"])
}

func TestGetTransactions(t *testing.T) {
	router := setupRouter()

	// Add a deposit first
	body := model.TransactionRequest{
		Type:   model.Deposit,
		Amount: 25,
	}
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", "/transaction", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	req, _ = http.NewRequest("GET", "/transactions", nil)
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var txs []model.Transaction
	err := json.Unmarshal(resp.Body.Bytes(), &txs)
	assert.NoError(t, err)
	assert.Len(t, txs, 1)
	assert.Equal(t, model.Deposit, txs[0].Type)
}
