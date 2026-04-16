package service

import (
	"testing"
	"transactions/internal/model"
)

// mockRepo satisfies the Repo interface without touching the real store
type mockRepo struct {
	accounts     map[int]*model.Account
	transactions []*model.Transaction
	nextAccID    int
	nextTxID     int
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		accounts:  make(map[int]*model.Account),
		nextAccID: 1,
		nextTxID:  1,
	}
}

func (m *mockRepo) SaveAccount(acc *model.Account) *model.Account {
	acc.AccountID = m.nextAccID
	m.accounts[m.nextAccID] = acc
	m.nextAccID++
	return acc
}

func (m *mockRepo) FindAccount(id int) (*model.Account, bool) {
	acc, ok := m.accounts[id]
	return acc, ok
}

func (m *mockRepo) SaveTransaction(tx *model.Transaction) *model.Transaction {
	tx.TransactionID = m.nextTxID
	m.transactions = append(m.transactions, tx)
	m.nextTxID++
	return tx
}

// --- Account tests ---

func TestCreateAccount(t *testing.T) {
	svc := New(newMockRepo())

	acc, err := svc.CreateAccount("12345678900")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if acc.AccountID != 1 {
		t.Errorf("expected account_id 1, got %d", acc.AccountID)
	}
	if acc.DocumentNumber != "12345678900" {
		t.Errorf("expected document_number 12345678900, got %s", acc.DocumentNumber)
	}
}

func TestCreateAccount_EmptyDocNumber(t *testing.T) {
	svc := New(newMockRepo())

	_, err := svc.CreateAccount("")
	if err == nil {
		t.Fatal("expected error for empty document_number")
	}
}

func TestGetAccount(t *testing.T) {
	svc := New(newMockRepo())
	svc.CreateAccount("12345678900")

	acc, err := svc.GetAccount(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if acc.AccountID != 1 {
		t.Errorf("expected account_id 1, got %d", acc.AccountID)
	}
}

func TestGetAccount_NotFound(t *testing.T) {
	svc := New(newMockRepo())

	_, err := svc.GetAccount(999)
	if err == nil {
		t.Fatal("expected error for non-existent account")
	}
}

// --- Transaction tests ---

func TestCreateTransaction_CreditVoucher(t *testing.T) {
	svc := New(newMockRepo())
	svc.CreateAccount("12345678900")

	tx, err := svc.CreateTransaction(1, 4, 100.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tx.Amount != 100.0 {
		t.Errorf("credit voucher should stay positive, got %f", tx.Amount)
	}
}

func TestCreateTransaction_PurchaseBecomesNegative(t *testing.T) {
	svc := New(newMockRepo())
	svc.CreateAccount("12345678900")

	tx, err := svc.CreateTransaction(1, 1, 50.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tx.Amount != -50.0 {
		t.Errorf("purchase should be -50, got %f", tx.Amount)
	}
}

func TestCreateTransaction_WithdrawalBecomesNegative(t *testing.T) {
	svc := New(newMockRepo())
	svc.CreateAccount("12345678900")

	tx, err := svc.CreateTransaction(1, 3, 200.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tx.Amount != -200.0 {
		t.Errorf("withdrawal should be -200, got %f", tx.Amount)
	}
}

func TestCreateTransaction_AlreadyNegativeStaysNegative(t *testing.T) {
	svc := New(newMockRepo())
	svc.CreateAccount("12345678900")

	// caller already sent a negative value — should stay the same
	tx, err := svc.CreateTransaction(1, 1, -50.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tx.Amount != -50.0 {
		t.Errorf("expected -50, got %f", tx.Amount)
	}
}

func TestCreateTransaction_AccountNotFound(t *testing.T) {
	svc := New(newMockRepo())

	_, err := svc.CreateTransaction(999, 1, 50.0)
	if err == nil {
		t.Fatal("expected error for non-existent account")
	}
}

func TestCreateTransaction_InvalidOpType(t *testing.T) {
	svc := New(newMockRepo())
	svc.CreateAccount("12345678900")

	_, err := svc.CreateTransaction(1, 99, 50.0)
	if err == nil {
		t.Fatal("expected error for invalid operation type")
	}
}

func TestCreateTransaction_ZeroAmount(t *testing.T) {
	svc := New(newMockRepo())
	svc.CreateAccount("12345678900")

	_, err := svc.CreateTransaction(1, 1, 0)
	if err == nil {
		t.Fatal("expected error for zero amount")
	}
}
