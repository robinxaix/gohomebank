package report

import (
	"path/filepath"
	"testing"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestFilterTransactionsByAccountIncludesDestinationTransfers(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	filtered := FilterTransactions(book.Transactions, TransactionFilter{
		AccountIDs: []int{3},
	})

	if len(filtered) != 2 {
		t.Fatalf("filtered length = %d, want 2", len(filtered))
	}
	if filtered[0].Memo != "Yen deposit" {
		t.Fatalf("first filtered memo = %q, want Yen deposit", filtered[0].Memo)
	}
	if filtered[1].Memo != "EUR to JPY transfer" {
		t.Fatalf("second filtered memo = %q, want EUR to JPY transfer", filtered[1].Memo)
	}
}

func TestFilterTransactionsByDateRangeAndStatus(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	filtered := FilterTransactions(book.Transactions, TransactionFilter{
		MinDate:  738523,
		MaxDate:  738524,
		Statuses: []int{1},
	})

	if len(filtered) != 2 {
		t.Fatalf("filtered length = %d, want 2", len(filtered))
	}
	if filtered[0].Date != 738523 {
		t.Fatalf("first filtered date = %d, want 738523", filtered[0].Date)
	}
	if filtered[1].Date != 738524 {
		t.Fatalf("second filtered date = %d, want 738524", filtered[1].Date)
	}
}

func TestFilterTransactionsByPayeeCategoryAndTag(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	byPayee := FilterTransactions(book.Transactions, TransactionFilter{
		PayeeIDs: []int{1},
	})
	if len(byPayee) != 1 {
		t.Fatalf("payee filtered length = %d, want 1", len(byPayee))
	}
	if byPayee[0].Memo != "Groceries" {
		t.Fatalf("payee filtered memo = %q, want Groceries", byPayee[0].Memo)
	}

	bySplitCategory := FilterTransactions(book.Transactions, TransactionFilter{
		CategoryIDs: []int{1},
	})
	if len(bySplitCategory) != 1 {
		t.Fatalf("category filtered length = %d, want 1", len(bySplitCategory))
	}
	if bySplitCategory[0].Memo != "Groceries" {
		t.Fatalf("category filtered memo = %q, want Groceries", bySplitCategory[0].Memo)
	}

	byTag := FilterTransactions(book.Transactions, TransactionFilter{
		TagIDs: []int{1},
	})
	if len(byTag) != 1 {
		t.Fatalf("tag filtered length = %d, want 1", len(byTag))
	}
	if byTag[0].Memo != "Groceries" {
		t.Fatalf("tag filtered memo = %q, want Groceries", byTag[0].Memo)
	}
}

func TestFilterTransactionsByAmountTextAndPaymode(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	byAmount := FilterTransactions(book.Transactions, TransactionFilter{
		MinAmount: book.Transactions[0].ParsedAmount,
		MaxAmount: book.Transactions[0].ParsedAmount,
	})
	if len(byAmount) != 1 {
		t.Fatalf("amount filtered length = %d, want 1", len(byAmount))
	}
	if byAmount[0].Memo != "Groceries" {
		t.Fatalf("amount filtered memo = %q, want Groceries", byAmount[0].Memo)
	}

	byText := FilterTransactions(book.Transactions, TransactionFilter{
		Text: "jpy",
	})
	if len(byText) != 1 {
		t.Fatalf("text filtered length = %d, want 1", len(byText))
	}
	if byText[0].Memo != "EUR to JPY transfer" {
		t.Fatalf("text filtered memo = %q, want EUR to JPY transfer", byText[0].Memo)
	}

	byPaymode := FilterTransactions(book.Transactions, TransactionFilter{
		Paymodes: []int{6},
	})
	if len(byPaymode) != 1 {
		t.Fatalf("paymode filtered length = %d, want 1", len(byPaymode))
	}
	if byPaymode[0].Memo != "Groceries" {
		t.Fatalf("paymode filtered memo = %q, want Groceries", byPaymode[0].Memo)
	}
}

func TestTransactionFilterFromSavedFilter(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	filter, err := TransactionFilterFromSaved(book.Filters[0], book)
	if err != nil {
		t.Fatalf("TransactionFilterFromSaved returned error: %v", err)
	}

	filtered := FilterTransactions(book.Transactions, filter)
	if len(filtered) != 1 {
		t.Fatalf("filtered length = %d, want 1", len(filtered))
	}
	if filtered[0].Memo != "Groceries" {
		t.Fatalf("filtered memo = %q, want Groceries", filtered[0].Memo)
	}
	if len(filter.AccountIDs) != 1 || filter.AccountIDs[0] != 1 {
		t.Fatalf("AccountIDs = %#v, want [1]", filter.AccountIDs)
	}
	if len(filter.CategoryIDs) != 1 || filter.CategoryIDs[0] != 2 {
		t.Fatalf("CategoryIDs = %#v, want [2]", filter.CategoryIDs)
	}
	if len(filter.TagIDs) != 1 || filter.TagIDs[0] != 1 {
		t.Fatalf("TagIDs = %#v, want [1]", filter.TagIDs)
	}
}

func TestTransactionFilterFromSavedIDListsWithPipePayloads(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	saved := book.Filters[0]
	saved.Groups = map[string]string{
		"acc": "1|1|3",
		"pay": "1|1",
		"cat": "1|1|2",
		"tag": "1|1",
		"mod": "1|6",
	}

	filter, err := TransactionFilterFromSaved(saved, book)
	if err != nil {
		t.Fatalf("TransactionFilterFromSaved returned error: %v", err)
	}

	if len(filter.AccountIDs) != 2 || filter.AccountIDs[0] != 1 || filter.AccountIDs[1] != 3 {
		t.Fatalf("AccountIDs = %#v, want [1 3]", filter.AccountIDs)
	}
	if len(filter.PayeeIDs) != 1 || filter.PayeeIDs[0] != 1 {
		t.Fatalf("PayeeIDs = %#v, want [1]", filter.PayeeIDs)
	}
	if len(filter.CategoryIDs) != 2 || filter.CategoryIDs[0] != 1 || filter.CategoryIDs[1] != 2 {
		t.Fatalf("CategoryIDs = %#v, want [1 2]", filter.CategoryIDs)
	}
	if len(filter.TagIDs) != 1 || filter.TagIDs[0] != 1 {
		t.Fatalf("TagIDs = %#v, want [1]", filter.TagIDs)
	}
	if len(filter.Paymodes) != 1 || filter.Paymodes[0] != 6 {
		t.Fatalf("Paymodes = %#v, want [6]", filter.Paymodes)
	}
}

func TestTransactionFilterFromSavedCustomDateRange(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	saved := book.Filters[0]
	saved.Groups["dat"] = "1|1,738522,738523"

	filter, err := TransactionFilterFromSaved(saved, book)
	if err != nil {
		t.Fatalf("TransactionFilterFromSaved returned error: %v", err)
	}
	if filter.MinDate != 738522 {
		t.Fatalf("MinDate = %d, want 738522", filter.MinDate)
	}
	if filter.MaxDate != 738523 {
		t.Fatalf("MaxDate = %d, want 738523", filter.MaxDate)
	}
}

func TestTransactionFilterFromSavedCustomDateRangeWithPipePayload(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	saved := book.Filters[0]
	saved.Groups["dat"] = "1|1|738522|738523"

	filter, err := TransactionFilterFromSaved(saved, book)
	if err != nil {
		t.Fatalf("TransactionFilterFromSaved returned error: %v", err)
	}
	if filter.MinDate != 738522 {
		t.Fatalf("MinDate = %d, want 738522", filter.MinDate)
	}
	if filter.MaxDate != 738523 {
		t.Fatalf("MaxDate = %d, want 738523", filter.MaxDate)
	}
}

func TestTransactionFilterFromSavedAmountTextAndType(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	saved := book.Filters[0]
	saved.Groups = map[string]string{
		"amt": "1|-42.25,-42.25",
		"txt": "1|0¤Groceries¤",
		"typ": "1|1,0,0,0",
	}

	filter, err := TransactionFilterFromSaved(saved, book)
	if err != nil {
		t.Fatalf("TransactionFilterFromSaved returned error: %v", err)
	}

	if filter.MinAmount.String() != "-42.25" {
		t.Fatalf("MinAmount = %q, want -42.25", filter.MinAmount.String())
	}
	if filter.MaxAmount.String() != "-42.25" {
		t.Fatalf("MaxAmount = %q, want -42.25", filter.MaxAmount.String())
	}
	if filter.Text != "Groceries" {
		t.Fatalf("Text = %q, want Groceries", filter.Text)
	}
	if !filter.IncludeNormalExpense || filter.IncludeNormalIncome || filter.IncludeTransferExpense || filter.IncludeTransferIncome {
		t.Fatalf("type flags = %#v", filter)
	}

	filtered := FilterTransactions(book.Transactions, filter)
	if len(filtered) != 1 {
		t.Fatalf("filtered length = %d, want 1", len(filtered))
	}
	if filtered[0].Memo != "Groceries" {
		t.Fatalf("filtered memo = %q, want Groceries", filtered[0].Memo)
	}
}

func TestTransactionFilterFromSavedAmountRangeWithPipePayload(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	saved := book.Filters[0]
	saved.Groups = map[string]string{
		"amt": "1|-42.25|-42.25",
	}

	filter, err := TransactionFilterFromSaved(saved, book)
	if err != nil {
		t.Fatalf("TransactionFilterFromSaved returned error: %v", err)
	}

	if filter.MinAmount.String() != "-42.25" {
		t.Fatalf("MinAmount = %q, want -42.25", filter.MinAmount.String())
	}
	if filter.MaxAmount.String() != "-42.25" {
		t.Fatalf("MaxAmount = %q, want -42.25", filter.MaxAmount.String())
	}
}

func TestTransactionFilterFromSavedStatusAndTypeWithPipePayloads(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	saved := book.Filters[0]
	saved.Groups = map[string]string{
		"sta": "1|0|1|0",
		"typ": "1|1|0|0|0",
	}

	filter, err := TransactionFilterFromSaved(saved, book)
	if err != nil {
		t.Fatalf("TransactionFilterFromSaved returned error: %v", err)
	}

	if len(filter.Statuses) != 1 || filter.Statuses[0] != 1 {
		t.Fatalf("Statuses = %#v, want [1]", filter.Statuses)
	}
	if !filter.IncludeNormalExpense || filter.IncludeNormalIncome || filter.IncludeTransferExpense || filter.IncludeTransferIncome {
		t.Fatalf("type flags = %#v", filter)
	}
}

func TestTransactionFilterFromSavedWithAmountScaleMatchesZeroDecimalAmounts(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	saved := book.Filters[0]
	saved.Groups = map[string]string{
		"amt": "1|1250,1250",
	}

	filter, err := TransactionFilterFromSavedWithAmountScale(saved, book, 0)
	if err != nil {
		t.Fatalf("TransactionFilterFromSavedWithAmountScale returned error: %v", err)
	}

	if filter.MinAmount.String() != "1250" {
		t.Fatalf("MinAmount = %q, want 1250", filter.MinAmount.String())
	}
	filtered := FilterTransactions(book.Transactions, filter)
	if len(filtered) != 1 {
		t.Fatalf("filtered length = %d, want 1", len(filtered))
	}
	if filtered[0].Memo != "Yen deposit" {
		t.Fatalf("filtered memo = %q, want Yen deposit", filtered[0].Memo)
	}
}

func TestTransactionFilterFromSavedWithBookContextUsesSingleAccountScale(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	saved := book.Filters[0]
	saved.Groups = map[string]string{
		"acc": "1|3",
		"amt": "1|1250,1250",
	}

	filter, err := TransactionFilterFromSavedWithBookContext(saved, book)
	if err != nil {
		t.Fatalf("TransactionFilterFromSavedWithBookContext returned error: %v", err)
	}

	if filter.MinAmount.Scale() != 0 {
		t.Fatalf("MinAmount scale = %d, want 0", filter.MinAmount.Scale())
	}
	filtered := FilterTransactions(book.Transactions, filter)
	if len(filtered) != 1 {
		t.Fatalf("filtered length = %d, want 1", len(filtered))
	}
	if filtered[0].Memo != "Yen deposit" {
		t.Fatalf("filtered memo = %q, want Yen deposit", filtered[0].Memo)
	}
}

func TestFilterTransactionsWithEmptyFilterReturnsCopy(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	filtered := FilterTransactions(book.Transactions, TransactionFilter{})

	if len(filtered) != len(book.Transactions) {
		t.Fatalf("filtered length = %d, want %d", len(filtered), len(book.Transactions))
	}
	if len(filtered) > 0 {
		filtered[0].Memo = "mutated"
		if book.Transactions[0].Memo == "mutated" {
			t.Fatal("FilterTransactions returned aliases for transaction values")
		}
	}
}

// SavedFilterFromTransactionFilter tests

func TestSavedFilterFromTransactionFilter_RoundTripsAccountIDs(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	filter := TransactionFilter{
		AccountIDs: []int{1, 2, 3},
	}

	saved := SavedFilterFromTransactionFilter(filter, book)

	if saved.Groups["acc"] != "1|1,2,3" {
		t.Errorf("acc = %q, want %q", saved.Groups["acc"], "1|1,2,3")
	}
}

func TestSavedFilterFromTransactionFilter_RoundTripsPayeeIDs(t *testing.T) {
	filter := TransactionFilter{
		PayeeIDs: []int{5, 10, 15},
	}

	saved := SavedFilterFromTransactionFilter(filter, nil)

	if saved.Groups["pay"] != "1|5,10,15" {
		t.Errorf("pay = %q, want %q", saved.Groups["pay"], "1|5,10,15")
	}
}

func TestSavedFilterFromTransactionFilter_RoundTripsCategoryIDs(t *testing.T) {
	filter := TransactionFilter{
		CategoryIDs: []int{3, 7},
	}

	saved := SavedFilterFromTransactionFilter(filter, nil)

	if saved.Groups["cat"] != "1|3,7" {
		t.Errorf("cat = %q, want %q", saved.Groups["cat"], "1|3,7")
	}
}

func TestSavedFilterFromTransactionFilter_RoundTripsDateRange(t *testing.T) {
	filter := TransactionFilter{
		MinDate: 730000,
		MaxDate: 735000,
	}

	saved := SavedFilterFromTransactionFilter(filter, nil)

	if saved.Groups["dat"] != "1|730000,735000" {
		t.Errorf("dat = %q, want %q", saved.Groups["dat"], "1|730000,735000")
	}
}

func TestSavedFilterFromTransactionFilter_RoundTripsAmountRange(t *testing.T) {
	filter := TransactionFilter{
		MinAmount: money.NewMinorUnits(-1000, 2),
		MaxAmount: money.NewMinorUnits(500, 2),
	}

	saved := SavedFilterFromTransactionFilter(filter, nil)

	if saved.Groups["amt"] != "1|-10.00,5.00" {
		t.Errorf("amt = %q, want %q", saved.Groups["amt"], "1|-10.00,5.00")
	}
}

func TestSavedFilterFromTransactionFilter_RoundTripsTypeFlags(t *testing.T) {
	filter := TransactionFilter{
		IncludeNormalExpense:   true,
		IncludeNormalIncome:    false,
		IncludeTransferExpense: true,
		IncludeTransferIncome:  false,
	}

	saved := SavedFilterFromTransactionFilter(filter, nil)

	if saved.Groups["typ"] != "1|1,0,1,0" {
		t.Errorf("typ = %q, want %q", saved.Groups["typ"], "1|1,0,1,0")
	}
}

func TestSavedFilterFromTransactionFilter_RoundTripsStatuses(t *testing.T) {
	filter := TransactionFilter{
		Statuses: []int{1, 2},
	}

	saved := SavedFilterFromTransactionFilter(filter, nil)

	if saved.Groups["sta"] != "1|0,1,1" {
		t.Errorf("sta = %q, want %q", saved.Groups["sta"], "1|0,1,1")
	}
}

func TestSavedFilterFromTransactionFilter_RoundTripsText(t *testing.T) {
	filter := TransactionFilter{
		Text: "grocery",
	}

	saved := SavedFilterFromTransactionFilter(filter, nil)

	if saved.Groups["txt"] != "1|¤¤grocery" {
		t.Errorf("txt = %q, want %q", saved.Groups["txt"], "1|¤¤grocery")
	}
}

func TestSavedFilterFromTransactionFilter_EmptyFieldsOmitted(t *testing.T) {
	filter := TransactionFilter{
		AccountIDs: []int{1},
		PayeeIDs:   nil,
	}

	saved := SavedFilterFromTransactionFilter(filter, nil)

	if _, ok := saved.Groups["acc"]; !ok {
		t.Error("acc should be present")
	}
	if _, ok := saved.Groups["pay"]; ok {
		t.Error("pay should be omitted")
	}
}

func TestUpdateSavedFilterWithTransactionFilter_ClearsUnsetFields(t *testing.T) {
	saved := &model.Filter{
		Groups: map[string]string{
			"acc": "1|1,2",
			"pay": "1|5",
		},
	}

	filter := TransactionFilter{
		AccountIDs: []int{3},
		PayeeIDs:   nil,
	}

	UpdateSavedFilterWithTransactionFilter(saved, filter, nil)

	if saved.Groups["acc"] != "1|3" {
		t.Errorf("acc = %q, want %q", saved.Groups["acc"], "1|3")
	}
	if _, ok := saved.Groups["pay"]; ok {
		t.Error("pay should be deleted")
	}
}

func TestSavedFilterRoundTrip_FullFilter(t *testing.T) {
	book, err := xhb.LoadFile(filepath.Join("..", "..", "testdata", "minimal.xhb"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}

	original := TransactionFilter{
		AccountIDs:             []int{1, 3},
		PayeeIDs:               []int{2},
		CategoryIDs:            []int{5},
		TagIDs:                 []int{1}, // errands tag
		MinDate:                730000,
		MaxDate:                735000,
		MinAmount:              money.NewMinorUnits(-5000, 2),
		MaxAmount:              money.NewMinorUnits(10000, 2),
		Text:                   "grocery",
		Paymodes:               []int{1, 2},
		Statuses:               []int{1},
		IncludeNormalExpense:    true,
		IncludeNormalIncome:    true,
		IncludeTransferExpense: false,
		IncludeTransferIncome:  false,
	}

	saved := SavedFilterFromTransactionFilter(original, book)

	// The saved filter round-trips through the parse function
	restored, err := TransactionFilterFromSavedWithAmountScale(saved, book, 2)
	if err != nil {
		t.Fatalf("TransactionFilterFromSavedWithAmountScale returned error: %v", err)
	}

	if len(restored.AccountIDs) != len(original.AccountIDs) {
		t.Errorf("AccountIDs length = %d, want %d", len(restored.AccountIDs), len(original.AccountIDs))
	}
	if len(restored.PayeeIDs) != len(original.PayeeIDs) {
		t.Errorf("PayeeIDs length = %d, want %d", len(restored.PayeeIDs), len(original.PayeeIDs))
	}
	if restored.Text != original.Text {
		t.Errorf("Text = %q, want %q", restored.Text, original.Text)
	}
	if restored.IncludeNormalExpense != original.IncludeNormalExpense {
		t.Errorf("IncludeNormalExpense = %v, want %v", restored.IncludeNormalExpense, original.IncludeNormalExpense)
	}
}
