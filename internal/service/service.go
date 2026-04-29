package service

import (
	"fmt"
	"log"
	"math"
	"time"
	"transactions/internal/model"
)

type Repo interface {
	SaveAccount(acc *model.Account) *model.Account
	FindAccount(id int) (*model.Account, bool)
	SaveTransaction(tx *model.Transaction) *model.Transaction
	GetAccountTransactions(accountID int) []*model.Transaction
	UpdateTransaction(tx *model.Transaction)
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
		log.Println("error: CreateAccount called with empty document_number")
		return nil, fmt.Errorf("document_number is required")
	}
	log.Printf("creating account for document_number %s", docNumber)
	acc := &model.Account{DocumentNumber: docNumber}
	return s.repo.SaveAccount(acc), nil
}

func (s *Service) GetAccount(id int) (*model.Account, error) {
	log.Printf("fetching account %d", id)
	acc, ok := s.repo.FindAccount(id)
	if !ok {
		log.Printf("error: account %d not found", id)
		return nil, fmt.Errorf("account %d not found", id)
	}
	return acc, nil
}

func (s *Service) CreateTransaction(accountID, opTypeID int, amount, balance float64) (*model.Transaction, error) {
	log.Printf("creating transaction for account %d, operation_type %d, amount %.2f", accountID, opTypeID, amount)

	if _, ok := s.repo.FindAccount(accountID); !ok {
		log.Printf("error: account %d not found", accountID)
		return nil, fmt.Errorf("account %d not found", accountID)
	}
	if _, ok := model.OperationTypes[opTypeID]; !ok {
		log.Printf("error: invalid operation_type_id %d", opTypeID)
		return nil, fmt.Errorf("operation_type_id %d is not valid", opTypeID)
	}
	if amount == 0 {
		log.Println("error: transaction amount cannot be zero")
		return nil, fmt.Errorf("amount cannot be zero")
	}

	// enforce sign rules regardless of what the caller sends
	if mustBeNegative[opTypeID] && amount > 0 {
		amount = -amount
	} else if !mustBeNegative[opTypeID] && amount < 0 {
		amount = -amount
	}
	balance = amount

	tx := &model.Transaction{
		AccountID:       accountID,
		OperationTypeID: opTypeID,
		Amount:          amount,
		Balance:         balance,
		EventDate:       time.Now(),
	}

	rebalancesBalance := s.Rebalance(tx)
	tx.Balance = rebalancesBalance

	s.repo.SaveTransaction(tx)
	s.LogAccountTransactions(tx)

	return tx, nil
}

func (s *Service) Rebalance(tx *model.Transaction) float64 {
	if tx.Balance < 0 {
		return tx.Balance
	}
	balanceAvail := tx.Balance

	transactions := s.repo.GetAccountTransactions(tx.AccountID)

	for _, transaction := range transactions {
		if balanceAvail <= 0 {
			break
		}
		if transaction.Balance < 0 {
			if math.Abs(transaction.Balance) <= balanceAvail {
				balanceAvail += transaction.Balance
				transaction.Balance = 0
				//log.Println("TransactionID -107: ", transaction.TransactionID)
				s.repo.UpdateTransaction(transaction)
			} else {
				transaction.Balance = transaction.Balance + balanceAvail
				balanceAvail = 0
				s.repo.UpdateTransaction(transaction)
			}
		}
	}
	log.Println("Avaialble Credit amount post rebalance : ", balanceAvail)
	return balanceAvail
}

func (s *Service) LogAccountTransactions(tx *model.Transaction) {
	transactions := s.repo.GetAccountTransactions(tx.AccountID)

	for _, tx := range transactions {
		log.Println("|", tx.TransactionID, "|", tx.AccountID, "|", tx.Amount, "|", tx.Balance)
	}
}
