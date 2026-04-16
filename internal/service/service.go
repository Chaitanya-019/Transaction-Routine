package service

import (
	"fmt"
	"time"
	"transactions/internal/model"
)

type Repo interface {
	SaveAccount(acc *model.Account) *model.Account
	FindAccount(id int) (*model.Account, bool)
	SaveTransaction(tx *model.Transaction) *model.Transaction
}

// purchases and withdrawals must always be negative
var mustBeNegative = map[int]bool{1: true, 2: true, 3: true}

type Service struct {
	repo Repo
}

func New(repo Repo) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateAccount(docNumber string) (*model.Account, error) {
	if docNumber == "" {
		return nil, fmt.Errorf("document_number is required")
	}
	acc := &model.Account{DocumentNumber: docNumber}
	return s.repo.SaveAccount(acc), nil
}

func (s *Service) GetAccount(id int) (*model.Account, error) {
	acc, ok := s.repo.FindAccount(id)
	if !ok {
		return nil, fmt.Errorf("account %d not found", id)
	}
	return acc, nil
}

func (s *Service) CreateTransaction(accountID, opTypeID int, amount float64) (*model.Transaction, error) {
	if _, ok := s.repo.FindAccount(accountID); !ok {
		return nil, fmt.Errorf("account %d not found", accountID)
	}
	if _, ok := model.OperationTypes[opTypeID]; !ok {
		return nil, fmt.Errorf("operation_type_id %d is not valid", opTypeID)
	}
	if amount == 0 {
		return nil, fmt.Errorf("amount cannot be zero")
	}

	// enforce sign rules regardless of what the caller sends
	if mustBeNegative[opTypeID] && amount > 0 {
		amount = -amount
	} else if !mustBeNegative[opTypeID] && amount < 0 {
		amount = -amount
	}

	tx := &model.Transaction{
		AccountID:       accountID,
		OperationTypeID: opTypeID,
		Amount:          amount,
		EventDate:       time.Now(),
	}
	return s.repo.SaveTransaction(tx), nil
}
