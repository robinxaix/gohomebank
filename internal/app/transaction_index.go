package app

import (
	"sort"
	"sync"

	"github.com/robinxaix/gohomebank/internal/model"
)

type TransactionIndex struct {
	mu sync.RWMutex
	// accountID -> sorted transactions by date
	byAccount map[int][]*model.Transaction
	// date -> sorted transactions
	byDate map[int][]*model.Transaction
	// all transactions sorted by date
	all []*model.Transaction
}

var txnIndex *TransactionIndex

func NewTransactionIndex() *TransactionIndex {
	return &TransactionIndex{
		byAccount: make(map[int][]*model.Transaction),
		byDate:    make(map[int][]*model.Transaction),
		all:       make([]*model.Transaction, 0),
	}
}

func BuildTransactionIndex(book *model.Book) {
	if book == nil {
		return
	}

	idx := NewTransactionIndex()
	for i := range book.Transactions {
		txn := &book.Transactions[i]
		idx.insert(txn)
	}
	txnIndex = idx
}

func (idx *TransactionIndex) insert(txn *model.Transaction) {
	if idx == nil {
		return
	}

	idx.mu.Lock()
	defer idx.mu.Unlock()

	// Add to byAccount
	accountIDs := getAccountIDs(txn)
	for _, aid := range accountIDs {
		idx.byAccount[aid] = append(idx.byAccount[aid], txn)
	}

	// Add to byDate
	idx.byDate[txn.Date] = append(idx.byDate[txn.Date], txn)

	// Add to all
	idx.all = append(idx.all, txn)
}

func (idx *TransactionIndex) remove(txn *model.Transaction) {
	if idx == nil {
		return
	}

	idx.mu.Lock()
	defer idx.mu.Unlock()

	// Remove from byAccount
	accountIDs := getAccountIDs(txn)
	for _, aid := range accountIDs {
		txns := idx.byAccount[aid]
		for i, t := range txns {
			if t == txn {
				idx.byAccount[aid] = append(txns[:i], txns[i+1:]...)
				break
			}
		}
	}

	// Remove from byDate
	txns := idx.byDate[txn.Date]
	for i, t := range txns {
		if t == txn {
			idx.byDate[txn.Date] = append(txns[:i], txns[i+1:]...)
			break
		}
	}

	// Remove from all
	for i, t := range idx.all {
		if t == txn {
			idx.all = append(idx.all[:i], idx.all[i+1:]...)
			break
		}
	}
}

func (idx *TransactionIndex) GetByAccount(accountID int) []*model.Transaction {
	if idx == nil {
		return nil
	}

	idx.mu.RLock()
	defer idx.mu.RUnlock()

	return idx.byAccount[accountID]
}

func (idx *TransactionIndex) GetByDate(date int) []*model.Transaction {
	if idx == nil {
		return nil
	}

	idx.mu.RLock()
	defer idx.mu.RUnlock()

	return idx.byDate[date]
}

func (idx *TransactionIndex) GetAll() []*model.Transaction {
	if idx == nil {
		return nil
	}

	idx.mu.RLock()
	defer idx.mu.RUnlock()

	return idx.all
}

func (idx *TransactionIndex) Rebuild(book *model.Book) {
	if book == nil {
		return
	}

	idx.mu.Lock()
	defer idx.mu.Unlock()

	idx.byAccount = make(map[int][]*model.Transaction)
	idx.byDate = make(map[int][]*model.Transaction)
	idx.all = make([]*model.Transaction, 0)

	for i := range book.Transactions {
		txn := &book.Transactions[i]
		accountIDs := getAccountIDs(txn)
		for _, aid := range accountIDs {
			idx.byAccount[aid] = append(idx.byAccount[aid], txn)
		}
		idx.byDate[txn.Date] = append(idx.byDate[txn.Date], txn)
		idx.all = append(idx.all, txn)
	}
}

func getAccountIDs(txn *model.Transaction) []int {
	ids := []int{txn.AccountID}
	if txn.DstAccountID != 0 {
		ids = append(ids, txn.DstAccountID)
	}
	return ids
}

func GetTransactionsByAccountIndexed(accountID int) []*model.Transaction {
	if txnIndex == nil {
		return nil
	}
	return txnIndex.GetByAccount(accountID)
}

func GetTransactionsSortedByDate() []*model.Transaction {
	if txnIndex == nil {
		return nil
	}

	all := txnIndex.GetAll()
	sorted := make([]*model.Transaction, len(all))
	copy(sorted, all)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Date > sorted[j].Date
	})

	return sorted
}
