# Transactions Routine

A REST API for managing cardholder accounts and transactions.

## Running

With Docker:
```bash
./run.sh
```

Without Docker:
```bash
go run cmd/api/main.go
```

Server starts on `:8081`.

## Endpoints

### Create an account

```
POST /accounts
```

```json
{ "document_number": "12345678900" }
```

### Get an account

```
GET /accounts/:id
```

### Create a transaction

```
POST /transactions
```

```json
{ "account_id": 1, "operation_type_id": 4, "amount": 123.45 }
```

**Operation types:**

| ID | Description               |
|----|---------------------------|
| 1  | Normal Purchase           |
| 2  | Purchase with installments|
| 3  | Withdrawal                |
| 4  | Credit Voucher            |

Purchases and withdrawals are always stored with a negative amount. Credit vouchers are positive. The API enforces this regardless of what you send.

## Tests

```bash
go test ./...
```

## Project structure

```
cmd/api/            entry point
internal/
  model/            data types
  store/            in-memory storage
  service/          business logic
  handler/          HTTP layer
```
