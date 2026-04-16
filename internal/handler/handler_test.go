package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"transactions/internal/service"
	"transactions/internal/store"
)

// spin up a fresh handler for each test so there's no shared state
func newTestHandler() *Handler {
	return New(service.New(store.New()))
}

// --- POST /accounts ---

func TestCreateAccount_Handler(t *testing.T) {
	h := newTestHandler()

	body := bytes.NewBufferString(`{"document_number":"12345678900"}`)
	req := httptest.NewRequest(http.MethodPost, "/accounts", body)
	w := httptest.NewRecorder()
	h.createAccount(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", w.Code)
	}

	var resp map[string]any
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["document_number"] != "12345678900" {
		t.Errorf("unexpected response body: %v", resp)
	}
}

func TestCreateAccount_MissingDocNumber(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	h.createAccount(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestCreateAccount_BadJSON(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(`not json`))
	w := httptest.NewRecorder()
	h.createAccount(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// --- GET /accounts/:id ---

func TestGetAccount_Handler(t *testing.T) {
	h := newTestHandler()
	h.svc.CreateAccount("12345678900")

	req := httptest.NewRequest(http.MethodGet, "/accounts/1", nil)
	w := httptest.NewRecorder()
	h.getAccount(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestGetAccount_NotFound(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/accounts/999", nil)
	w := httptest.NewRecorder()
	h.getAccount(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestGetAccount_InvalidID(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/accounts/abc", nil)
	w := httptest.NewRecorder()
	h.getAccount(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// --- POST /transactions ---

func TestCreateTransaction_Handler(t *testing.T) {
	h := newTestHandler()
	h.svc.CreateAccount("12345678900")

	body := bytes.NewBufferString(`{"account_id":1,"operation_type_id":4,"amount":123.45}`)
	req := httptest.NewRequest(http.MethodPost, "/transactions", body)
	w := httptest.NewRecorder()
	h.createTransaction(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", w.Code)
	}
}

func TestCreateTransaction_AccountNotFound(t *testing.T) {
	h := newTestHandler()

	body := bytes.NewBufferString(`{"account_id":999,"operation_type_id":1,"amount":50}`)
	req := httptest.NewRequest(http.MethodPost, "/transactions", body)
	w := httptest.NewRecorder()
	h.createTransaction(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestCreateTransaction_ZeroAmount(t *testing.T) {
	h := newTestHandler()
	h.svc.CreateAccount("12345678900")

	body := bytes.NewBufferString(`{"account_id":1,"operation_type_id":1,"amount":0}`)
	req := httptest.NewRequest(http.MethodPost, "/transactions", body)
	w := httptest.NewRecorder()
	h.createTransaction(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}
