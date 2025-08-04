package main

import (
	"github.com/gin-gonic/gin"
	"tiny-ledger/internal/handler"
	"tiny-ledger/internal/service"
)

func main() {
	ledger := service.NewLedgerService()
	h := handler.NewTransactionHandler(ledger)

	r := gin.Default()
	h.RegisterRoutes(r)

	err := r.Run(":8080")
	if err != nil {
		return
	}
}
