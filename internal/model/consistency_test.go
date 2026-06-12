package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConsistencyReport_Add(t *testing.T) {
	report := &ConsistencyReport{}
	report.Add("test fix %d", 1)
	assert.Len(t, report.Fixes, 1)
	assert.Equal(t, "test fix 1", report.Fixes[0])
}

func TestTransactionConsistency_DateClamping(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected int
	}{
		{"below min", HBMinDate - 1, HBMinDate},
		{"exact min", HBMinDate, HBMinDate},
		{"normal", 730000, 730000},
		{"exact max", HBMaxDate, HBMaxDate},
		{"above max", HBMaxDate + 1, HBMaxDate},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txn := &Transaction{Date: tt.input}
			book := &Book{}
			report := &ConsistencyReport{}
			TransactionConsistency(txn, book, report)
			assert.Equal(t, tt.expected, txn.Date)
		})
	}
}

func TestTransactionConsistency_MissingAccount(t *testing.T) {
	txn := &Transaction{Date: 730000, AccountID: 999}
	book := &Book{}
	report := &ConsistencyReport{}
	TransactionConsistency(txn, book, report)

	orphan := book.AccountByKey(txn.AccountID)
	assert.NotNil(t, orphan)
	assert.Len(t, report.Fixes, 1)
	assert.Contains(t, report.Fixes[0], "moved from missing account")
}

func TestTransactionConsistency_MissingCategory(t *testing.T) {
	book := &Book{Accounts: []Account{{Key: 1}}}
	txn := &Transaction{Date: 730000, AccountID: 1, CategoryID: 999}
	report := &ConsistencyReport{}

	TransactionConsistency(txn, book, report)
	assert.Equal(t, 0, txn.CategoryID)
	assert.Len(t, report.Fixes, 1)
	assert.Contains(t, report.Fixes[0], "cleared missing category")
}

func TestTransactionConsistency_SplitCategory(t *testing.T) {
	book := &Book{
		Accounts:   []Account{{Key: 1}},
		Categories: []Category{{Key: 1}},
	}
	txn := &Transaction{
		Date:        730000,
		AccountID:   1,
		CategoryID:  1,
		Splits:      []Split{{CategoryID: 1}},
	}
	report := &ConsistencyReport{}

	TransactionConsistency(txn, book, report)
	assert.Equal(t, 0, txn.CategoryID)
	assert.Len(t, report.Fixes, 1)
	assert.Contains(t, report.Fixes[0], "cleared category")
}

func TestTransactionConsistency_MissingPayee(t *testing.T) {
	book := &Book{Accounts: []Account{{Key: 1}}}
	txn := &Transaction{Date: 730000, AccountID: 1, PayeeID: 999}
	report := &ConsistencyReport{}

	TransactionConsistency(txn, book, report)
	assert.Equal(t, 0, txn.PayeeID)
	assert.Len(t, report.Fixes, 1)
	assert.Contains(t, report.Fixes[0], "cleared missing payee")
}

func TestTransactionConsistency_IntXferWithSplits(t *testing.T) {
	book := &Book{Accounts: []Account{{Key: 1}}}
	txn := &Transaction{
		Date:       730000,
		AccountID:  1,
		Flags:      OF_INTXFER,
		Paymode:    OLDPAYMODE_INTXFER,
		XferID:     100,
		Splits:     []Split{{}},
	}
	report := &ConsistencyReport{}

	TransactionConsistency(txn, book, report)
	assert.Equal(t, 0, txn.Flags&OF_INTXFER)
	assert.Equal(t, PAYMODE_XFER, txn.Paymode)
	assert.Equal(t, 0, txn.XferID)
	assert.Len(t, report.Fixes, 1)
	assert.Contains(t, report.Fixes[0], "removed intxfer")
}

func TestTransactionConsistency_NonXferClearsXferFields(t *testing.T) {
	book := &Book{Accounts: []Account{{Key: 1}}}
	txn := &Transaction{
		Date:         730000,
		AccountID:    1,
		Paymode:      PAYMODE_CASH,
		XferID:       100,
		DstAccountID: 2,
	}
	report := &ConsistencyReport{}

	TransactionConsistency(txn, book, report)
	assert.Equal(t, 0, txn.XferID)
	assert.Equal(t, 0, txn.DstAccountID)
	assert.Len(t, report.Fixes, 1)
	assert.Contains(t, report.Fixes[0], "cleared xfer fields")
}

func TestTransactionConsistency_MissingDstAccount(t *testing.T) {
	book := &Book{Accounts: []Account{{Key: 1}}}
	txn := &Transaction{
		Date:         730000,
		AccountID:    1,
		Flags:        OF_INTXFER,
		DstAccountID: 999,
	}
	report := &ConsistencyReport{}

	TransactionConsistency(txn, book, report)
	assert.NotEqual(t, 999, txn.DstAccountID)
	assert.Len(t, report.Fixes, 1)
	assert.Contains(t, report.Fixes[0], "moved intxfer")
}

func TestXferLinkConsistency_DanglingLink(t *testing.T) {
	book := &Book{
		Accounts: []Account{{Key: 1}, {Key: 2}},
		Transactions: []Transaction{
			{Date: 730000, AccountID: 1, DstAccountID: 2, Flags: OF_INTXFER, XferID: 100},
		},
	}
	report := &ConsistencyReport{}

	XferLinkConsistency(book, report)
	assert.Equal(t, 0, book.Transactions[0].XferID)
	assert.Len(t, report.Fixes, 1)
	assert.Contains(t, report.Fixes[0], "cleared dangling xfer link")
}

func TestXferLinkConsistency_MissingReverseLink(t *testing.T) {
	book := &Book{
		Accounts: []Account{{Key: 1}, {Key: 2}},
		Transactions: []Transaction{
			{Date: 730000, AccountID: 1, DstAccountID: 2, Flags: OF_INTXFER, XferID: 100},
			{Date: 730000, AccountID: 2, DstAccountID: 1, Flags: OF_INTXFER, XferID: 100},
		},
	}
	report := &ConsistencyReport{}

	XferLinkConsistency(book, report)
	assert.Equal(t, 100, book.Transactions[1].XferID)
	assert.Len(t, report.Fixes, 0)
}

func TestXferLinkConsistency_CompleteTransferLink(t *testing.T) {
	book := &Book{
		Accounts: []Account{{Key: 1}, {Key: 2}},
		Transactions: []Transaction{
			{Date: 730000, AccountID: 1, DstAccountID: 2, Flags: OF_INTXFER, XferID: 100},
			{Date: 730000, AccountID: 2, DstAccountID: 1, Flags: OF_INTXFER, XferID: 100},
		},
	}
	report := &ConsistencyReport{}

	XferLinkConsistency(book, report)
	assert.Equal(t, 100, book.Transactions[0].XferID)
	assert.Equal(t, 100, book.Transactions[1].XferID)
	assert.Len(t, report.Fixes, 0)
}

func TestXferLinkConsistency_MismatchedAccounts(t *testing.T) {
	book := &Book{
		Accounts: []Account{{Key: 1}, {Key: 2}, {Key: 3}},
		Transactions: []Transaction{
			{Date: 730000, AccountID: 1, DstAccountID: 2, Flags: OF_INTXFER, XferID: 100},
			{Date: 730000, AccountID: 3, DstAccountID: 1, Flags: OF_INTXFER, XferID: 100},
		},
	}
	report := &ConsistencyReport{}

	XferLinkConsistency(book, report)
	assert.Len(t, report.Fixes, 1)
	assert.Contains(t, report.Fixes[0], "mismatched accounts")
}

func TestAccountConsistency_EmptyName(t *testing.T) {
	acc := &Account{Key: 1, Name: ""}
	report := &ConsistencyReport{}

	AccountConsistency(acc, report)
	assert.Equal(t, "unnamed account", acc.Name)
	assert.Len(t, report.Fixes, 1)
}

func TestAccountConsistency_TrimmedName(t *testing.T) {
	acc := &Account{Key: 1, Name: "  My Account  "}
	report := &ConsistencyReport{}

	AccountConsistency(acc, report)
	assert.Equal(t, "My Account", acc.Name)
	assert.Len(t, report.Fixes, 0)
}

func TestCategoryConsistency_MissingParent(t *testing.T) {
	book := &Book{Categories: []Category{{Key: 1}}}
	cat := &Category{Key: 2, ParentID: 999, Flags: 1 << 0, Name: ""}
	report := &ConsistencyReport{}

	CategoryConsistency(cat, book, report)
	assert.Equal(t, 0, cat.ParentID)
	assert.Equal(t, 0, cat.Flags&(1<<0))
	assert.GreaterOrEqual(t, len(report.Fixes), 1)
}

func TestTagConsistency_SpacesReplaced(t *testing.T) {
	tag := &Tag{Key: 1, Name: "my tag"}
	report := &ConsistencyReport{}

	TagConsistency(tag, report)
	assert.Equal(t, "my-tag", tag.Name)
	assert.Len(t, report.Fixes, 1)
	assert.Contains(t, report.Fixes[0], "replaced spaces")
}

func TestSplitsConsistency_MissingCategory(t *testing.T) {
	book := &Book{}
	splits := []Split{{CategoryID: 999}, {CategoryID: 0}}
	report := &ConsistencyReport{}

	valid := SplitsConsistency(splits, book, report)
	assert.Equal(t, 0, valid)
	assert.Equal(t, 0, splits[0].CategoryID)
	assert.Len(t, report.Fixes, 1)
}

func TestSanityCheck_FullBook(t *testing.T) {
	book := &Book{
		Accounts:     []Account{{Key: 1, Name: ""}},
		Transactions: []Transaction{{Date: 730000, AccountID: 999}},
		Payees:       []Payee{{Name: "  payee  "}},
		Categories:   []Category{{Key: 1, Name: ""}},
		Tags:         []Tag{{Name: "my tag"}},
	}

	report := book.SanityCheck()
	assert.GreaterOrEqual(t, len(report.Fixes), 4)
}

func TestFavoriteConsistency_MissingCategory(t *testing.T) {
	book := &Book{}
	fav := &Favorite{CategoryID: 999}
	report := &ConsistencyReport{}

	FavoriteConsistency(fav, book, report)
	assert.Equal(t, 0, fav.CategoryID)
	assert.Len(t, report.Fixes, 1)
}

func TestPayeeConsistency_OldPaymode(t *testing.T) {
	pay := &Payee{Key: 1, Paymode: OLDPAYMODE_INTXFER}
	report := &ConsistencyReport{}

	PayeeConsistency(pay, report)
	assert.Equal(t, PAYMODE_XFER, pay.Paymode)
	assert.Len(t, report.Fixes, 1)
}

func TestAssignmentConsistency_OldPaymode(t *testing.T) {
	asg := &Assignment{Key: 1, Paymode: OLDPAYMODE_INTXFER}
	report := &ConsistencyReport{}

	AssignmentConsistency(asg, report)
	assert.Equal(t, PAYMODE_XFER, asg.Paymode)
	assert.Len(t, report.Fixes, 1)
}