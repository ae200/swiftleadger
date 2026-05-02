# SwiftLedger Payments API

A RESTful payment processing API built in Go, designed to support idempotent transaction creation, retry handling, and audit logging aligned with financial system best practices.

---

## 🚀 Overview

SwiftLedger provides:

* Transaction creation with **idempotency guarantees**
* Retrieval of transaction details
* Retry mechanism for failed/pending transactions
* PostgreSQL-backed persistence (Phase 4)
* Audit logging for compliance (PSD2 Article 94)

---

## 🧱 Tech Stack

* **Language:** Go (Golang)
* **Router:** Gorilla Mux
* **Database:** PostgreSQL
* **Containerization:** Docker
* **UUIDs:** google/uuid

---

## 📦 Project Structure

```text
.
├── main.go
├── go.mod
├── go.sum
├── README.md
```

---

## ⚙️ Setup Instructions

### 1. Clone the repository

```bash
git clone https://github.com/YOUR_USERNAME/YOUR_REPO.git
cd YOUR_REPO
```

---

### 2. Run PostgreSQL with Docker

```bash
docker run --name payments-db \
  -e POSTGRES_USER=adegbenga \
  -e POSTGRES_PASSWORD=yourpassword \
  -e POSTGRES_DB=payments \
  -p 5432:5432 \
  -d postgres:15
```

---

### 3. Connect to PostgreSQL

```bash
docker exec -it payments-db psql -U adegbenga -d payments
```

---

### 4. Enable UUID support

```sql
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
```

---

### 5. Create database schema

#### Transactions Table

```sql
CREATE TABLE transactions (
    id UUID PRIMARY KEY,
    client_id TEXT NOT NULL,
    amount NUMERIC(15,2) NOT NULL CHECK (amount > 0 AND amount <= 250000),
    currency TEXT NOT NULL CHECK (currency = 'GBP'),
    beneficiary_sort_code TEXT NOT NULL,
    beneficiary_account TEXT NOT NULL,
    idempotency_key TEXT NOT NULL UNIQUE,
    reference TEXT,
    status TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

---

#### Retry Audit Log Table

```sql
CREATE TABLE retry_audit_log (
    id SERIAL PRIMARY KEY,
    transaction_id UUID REFERENCES transactions(id),
    previous_status TEXT NOT NULL,
    new_status TEXT NOT NULL,
    retried_at TIMESTAMP DEFAULT NOW()
);
```

---

## ▶️ Running the API

```bash
go run main.go
```

Server will start on:

```text
http://localhost:8080
```

---

## 📡 API Endpoints

### 🔹 Create Transaction

**POST** `/v1/transactions`

#### Request Body

```json
{
  "client_id": "CLNT_HB",
  "amount": 100.00,
  "currency": "GBP",
  "beneficiary_sort_code": "123456",
  "beneficiary_account": "12345678",
  "idempotency_key": "unique-key-123",
  "reference": "Payment for invoice"
}
```

---

#### Responses

| Status | Description                              |
| ------ | ---------------------------------------- |
| 201    | Transaction created                      |
| 200    | Duplicate request (same idempotency key) |
| 400    | Validation error                         |

---

### 🔹 Get Transaction

**GET** `/v1/transactions/{id}`

#### Response

```json
{
  "success": true,
  "data": {
    "id": "...",
    "client_id": "CLNT_HB",
    "amount": 100,
    "currency": "GBP",
    "status": "PENDING"
  }
}
```

---

### 🔹 Retry Transaction

**POST** `/v1/transactions/{id}/retry`

#### Behaviour

* Updates transaction status
* Logs retry event in `retry_audit_log`

---

## 🔁 Idempotency Design

* Enforced using:

```sql
UNIQUE (idempotency_key)
```

* Duplicate requests:

  * Do not create new records
  * Return existing transaction

---

## 📊 Audit Logging (PSD2 Compliance)

The `retry_audit_log` table records:

* Transaction ID
* Previous status
* New status
* Timestamp of retry

This ensures:

* Full traceability
* Compliance with PSD2 Article 94
* Audit-ready transaction lifecycle tracking

---

## 🧪 Testing Idempotency

Attempt duplicate insert:

```sql
ERROR: duplicate key value violates unique constraint
```

---

## ⚠️ Known Limitations

* API layer still uses in-memory storage (to be replaced with DB queries)
* No authentication/authorization yet
* No rate limiting

---

## 🚀 Next Steps

* Integrate PostgreSQL into API handlers
* Add structured logging
* Implement authentication (OAuth2 / API keys)
* Add integration tests

---

## 📄 License

MIT License

---

## 👨‍💻 Author

Built as part of a payment systems engineering certification phase.
