# 🧾 Tiny Ledger

**Tiny Ledger** is a simple in-memory ledger written in Go. It provides RESTful APIs to support deposits, withdrawals, balance checks, and viewing transaction history.

---

## ✅ Features

- 💰 Deposit / Withdraw money
- 📊 Get current balance
- 📜 View transaction history

---

## 📦 API Usage

### 🔹 Deposit

```bash
curl -X POST http://localhost:8080/transaction \
  -H "Content-Type: application/json" \
  -d '{"type":"deposit", "amount":100}'
```

### 🔹 Withdraw

```bash
curl -X POST http://localhost:8080/transaction \
  -H "Content-Type: application/json" \
  -d '{"type":"withdrawal", "amount":50}'
```

### 🔹 Get Balance

```bash
curl http://localhost:8080/balance
```

**Response:**
```json
{
  "balance": 50
}
```

### 🔹 Get Transactions

```bash
curl http://localhost:8080/transactions
```

**Response:**
```json
[
  {
    "id": "8f1cfd3e-20f2-4d35-b5fd-0f2a2cbb01b1",
    "type": "deposit",
    "amount": 100,
    "timestamp": "2025-08-04T13:00:00Z"
  },
  {
    "id": "ccb91a10-d295-47e3-bd89-982f34a010d6",
    "type": "withdrawal",
    "amount": 50,
    "timestamp": "2025-08-04T13:05:00Z"
  }
]
```

---

## 🚀 Getting Started

### 🔧 Prerequisites

- Go **1.23+**

### ▶️ Run the Project

```bash
go mod tidy
go run cmd/main.go
```
