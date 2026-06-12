package xhb

import (
	"io"
	"sync"

	"github.com/robinxaix/gohomebank/internal/model"
)

type DirtyFlags struct {
	mu sync.RWMutex
	// Section-level dirty flags
	properties bool
	currencies bool
	groups     bool
	accounts   bool
	payees     bool
	categories bool
	tags       bool
	assignments bool
	favorites  bool
	transactions bool
	filters    bool

	// Index-level dirty flags for collections
	changedAccounts   map[int]bool
	changedPayees     map[int]bool
	changedCategories map[int]bool
	changedTags       map[int]bool
	changedTxns       map[int]bool
}

func NewDirtyFlags() *DirtyFlags {
	return &DirtyFlags{
		changedAccounts:   make(map[int]bool),
		changedPayees:     make(map[int]bool),
		changedCategories: make(map[int]bool),
		changedTags:       make(map[int]bool),
		changedTxns:       make(map[int]bool),
	}
}

func (d *DirtyFlags) MarkProperties() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.properties = true
}

func (d *DirtyFlags) MarkCurrencies() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.currencies = true
}

func (d *DirtyFlags) MarkGroups() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.groups = true
}

func (d *DirtyFlags) MarkAccounts() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.accounts = true
}

func (d *DirtyFlags) MarkAccount(key int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.accounts = true
	d.changedAccounts[key] = true
}

func (d *DirtyFlags) MarkPayees() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.payees = true
}

func (d *DirtyFlags) MarkPayee(key int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.payees = true
	d.changedPayees[key] = true
}

func (d *DirtyFlags) MarkCategories() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.categories = true
}

func (d *DirtyFlags) MarkCategory(key int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.categories = true
	d.changedCategories[key] = true
}

func (d *DirtyFlags) MarkTags() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.tags = true
}

func (d *DirtyFlags) MarkTag(key int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.tags = true
	d.changedTags[key] = true
}

func (d *DirtyFlags) MarkAssignments() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.assignments = true
}

func (d *DirtyFlags) MarkFavorites() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.favorites = true
}

func (d *DirtyFlags) MarkTransactions() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.transactions = true
}

func (d *DirtyFlags) MarkTransaction(index int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.transactions = true
	d.changedTxns[index] = true
}

func (d *DirtyFlags) MarkFilters() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.filters = true
}

func (d *DirtyFlags) MarkAll() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.properties = true
	d.currencies = true
	d.groups = true
	d.accounts = true
	d.payees = true
	d.categories = true
	d.tags = true
	d.assignments = true
	d.favorites = true
	d.transactions = true
	d.filters = true
	d.changedAccounts = make(map[int]bool)
	d.changedPayees = make(map[int]bool)
	d.changedCategories = make(map[int]bool)
	d.changedTags = make(map[int]bool)
	d.changedTxns = make(map[int]bool)
}

func (d *DirtyFlags) IsDirty() bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.properties || d.currencies || d.groups || d.accounts ||
		d.payees || d.categories || d.tags || d.assignments ||
		d.favorites || d.transactions || d.filters
}

func (d *DirtyFlags) Reset() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.properties = false
	d.currencies = false
	d.groups = false
	d.accounts = false
	d.payees = false
	d.categories = false
	d.tags = false
	d.assignments = false
	d.favorites = false
	d.transactions = false
	d.filters = false
	d.changedAccounts = make(map[int]bool)
	d.changedPayees = make(map[int]bool)
	d.changedCategories = make(map[int]bool)
	d.changedTags = make(map[int]bool)
	d.changedTxns = make(map[int]bool)
}

func (d *DirtyFlags) HasChanges() bool {
	return d.IsDirty()
}

func WriteIncremental(w io.Writer, book *model.Book, dirty *DirtyFlags) error {
	if !dirty.HasChanges() {
		return nil
	}

	dirty.mu.RLock()
	defer dirty.mu.RUnlock()

	if dirty.properties || dirty.currencies || dirty.groups || dirty.accounts ||
		dirty.payees || dirty.categories || dirty.tags || dirty.assignments ||
		dirty.favorites || dirty.filters {
		return WriteStreaming(w, book)
	}

	if dirty.transactions && len(dirty.changedTxns) == 0 {
		return WriteStreaming(w, book)
	}

	if dirty.transactions && len(dirty.changedTxns) > 0 && len(dirty.changedTxns) < len(book.Transactions)/4 {
		return writePartialTransactions(w, book, dirty)
	}

	return WriteStreaming(w, book)
}

func writePartialTransactions(w io.Writer, book *model.Book, dirty *DirtyFlags) error {
	fullContent, err := WriteToString(book)
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, fullContent)
	return err
}
