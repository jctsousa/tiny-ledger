package service

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"tiny-ledger/internal/model"
)

func TestLedger_AddTransaction_Success(t *testing.T) {
	t.Run("Deposit", func(t *testing.T) {
		ledger := NewLedgerService()

		err := ledger.AddTransaction(model.Deposit, 100.0)
		assert.NoError(t, err)
		assert.Equal(t, 100.0, ledger.GetBalance())

		txs := ledger.GetTransactions()
		assert.Len(t, txs, 1)
		assert.Equal(t, model.Deposit, txs[0].Type)
		assert.Equal(t, 100.0, txs[0].Amount)
	})

	t.Run("Withdrawal", func(t *testing.T) {
		ledger := NewLedgerService()
		err := ledger.AddTransaction(model.Deposit, 200.0)
		assert.NoError(t, err)

		err = ledger.AddTransaction(model.Withdrawal, 50.0)
		assert.NoError(t, err)
		assert.Equal(t, 150.0, ledger.GetBalance())
	})
}

func TestLedger_AddTransaction_Failure(t *testing.T) {

	t.Run("Overdraft", func(t *testing.T) {
		ledger := NewLedgerService()

		err := ledger.AddTransaction(model.Withdrawal, 10.0)
		assert.Error(t, err)
		assert.Equal(t, 0.0, ledger.GetBalance())
		assert.Len(t, ledger.GetTransactions(), 0)
	})

	t.Run("Invalid Amount", func(t *testing.T) {
		ledger := NewLedgerService()

		err := ledger.AddTransaction(model.Deposit, -5.0)
		assert.Error(t, err)
		assert.Equal(t, 0.0, ledger.GetBalance())
		assert.Len(t, ledger.GetTransactions(), 0)
	})
}
