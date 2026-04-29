package store

import (
	"sync"
	"transactions/internal/model"
)

// Store is a pure data-access layer. No validation, no business rules here.
type Store struct {
	mu           sync.RWMutex
	accounts     map[int]*model.Account
	transactions []*model.Transaction
	nextAccID    int
	nextTxID     int
}

func New() *Store {
	return &Store{
		accounts:  make(map[int]*model.Account),
		nextAccID: 1,
		nextTxID:  1,
	}
}

func (s *Store) SaveAccount(acc *model.Account) *model.Account {
	s.mu.Lock()
	defer s.mu.Unlock()

	acc.AccountID = s.nextAccID
	s.accounts[s.nextAccID] = acc
	s.nextAccID++
	return acc
}

func (s *Store) FindAccount(id int) (*model.Account, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	acc, ok := s.accounts[id]
	return acc, ok
}

func (s *Store) SaveTransaction(tx *model.Transaction) *model.Transaction {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx.TransactionID = s.nextTxID
	s.transactions = append(s.transactions, tx)
	s.nextTxID++
	return tx
}

func (s *Store) GetAccountTransactions(accountID int) []*model.Transaction {
	var accountTransactions []*model.Transaction
	for _, tx := range s.transactions {
		if tx.AccountID == accountID {
			accountTransactions = append(accountTransactions, tx)
		}
	}
	return accountTransactions
}

func (s *Store) UpdateTransaction(tx *model.Transaction) {
	s.mu.Lock()
	defer s.mu.Unlock()

	//log.Println("Updating transaction", tx.TransactionID)
	s.transactions[tx.TransactionID-1] = tx
	return
}
