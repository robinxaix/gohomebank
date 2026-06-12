package assign

import (
	"testing"

	"github.com/robinxaix/gohomebank/internal/model"
)

func TestApplyAssignments(t *testing.T) {
	book := &model.Book{
		Payees: []model.Payee{
			{Key: 1, Name: "Local Store"},
		},
		Categories: []model.Category{
			{Key: 2, Name: "Groceries"},
		},
		Assignments: []model.Assignment{
			{
				Key:        1,
				Field:      1,
				Search:     "grocery",
				PayeeID:    1,
				CategoryID: 2,
				Paymode:    model.PAYMODE_CCARD,
				Tags:       "errands",
				Notes:      "Auto-categorized",
			},
		},
	}

	txn := &model.Transaction{
		Memo: "Grocery store purchase",
	}

	matched, err := ApplyAssignments(book, txn)
	if err != nil {
		t.Fatalf("ApplyAssignments() returned error: %v", err)
	}

	if !matched {
		t.Fatalf("ApplyAssignments() = false, want true")
	}

	if txn.PayeeID != 1 {
		t.Errorf("PayeeID = %d, want 1", txn.PayeeID)
	}

	if txn.CategoryID != 2 {
		t.Errorf("CategoryID = %d, want 2", txn.CategoryID)
	}

	if txn.Paymode != model.PAYMODE_CCARD {
		t.Errorf("Paymode = %d, want %d", txn.Paymode, model.PAYMODE_CCARD)
	}

	if txn.Tags != "errands" {
		t.Errorf("Tags = %q, want %q", txn.Tags, "errands")
	}
}

func TestApplyAssignments_NoMatch(t *testing.T) {
	book := &model.Book{
		Assignments: []model.Assignment{
			{
				Key:    1,
				Field:  1,
				Search: "amazon",
			},
		},
	}

	txn := &model.Transaction{
		Memo: "Grocery store purchase",
	}

	matched, err := ApplyAssignments(book, txn)
	if err != nil {
		t.Fatalf("ApplyAssignments() returned error: %v", err)
	}

	if matched {
		t.Fatalf("ApplyAssignments() = true, want false")
	}
}

func TestApplyAssignmentsToAll(t *testing.T) {
	book := &model.Book{
		Payees: []model.Payee{
			{Key: 1, Name: "Local Store"},
		},
		Categories: []model.Category{
			{Key: 2, Name: "Groceries"},
		},
		Assignments: []model.Assignment{
			{
				Key:        1,
				Field:      1,
				Search:     "grocery",
				CategoryID: 2,
			},
		},
		Transactions: []model.Transaction{
			{Memo: "Grocery store"},
			{Memo: "Gas station"},
			{Memo: "Online grocery"},
		},
	}

	count, err := ApplyAssignmentsToAll(book)
	if err != nil {
		t.Fatalf("ApplyAssignmentsToAll() returned error: %v", err)
	}

	if count != 2 {
		t.Errorf("ApplyAssignmentsToAll() = %d, want 2", count)
	}

	if book.Transactions[0].CategoryID != 2 {
		t.Errorf("Transaction 0 CategoryID = %d, want 2", book.Transactions[0].CategoryID)
	}

	if book.Transactions[2].CategoryID != 2 {
		t.Errorf("Transaction 2 CategoryID = %d, want 2", book.Transactions[2].CategoryID)
	}
}

func TestFindMatchingAssignments(t *testing.T) {
	book := &model.Book{
		Payees: []model.Payee{
			{Key: 1, Name: "Local Store"},
		},
		Categories: []model.Category{
			{Key: 2, Name: "Groceries"},
		},
		Assignments: []model.Assignment{
			{
				Key:        1,
				Field:      1,
				Search:     "grocery",
				PayeeID:    1,
				CategoryID: 2,
				Tags:       "shopping",
			},
		},
	}

	txn := &model.Transaction{
		Memo: "Grocery store",
	}

	matches, err := FindMatchingAssignments(book, txn)
	if err != nil {
		t.Fatalf("FindMatchingAssignments() returned error: %v", err)
	}

	if len(matches) != 1 {
		t.Fatalf("FindMatchingAssignments() returned %d matches, want 1", len(matches))
	}

	if matches[0].CategoryName != "Groceries" {
		t.Errorf("CategoryName = %q, want %q", matches[0].CategoryName, "Groceries")
	}
}

func TestCreateAssignment(t *testing.T) {
	book := &model.Book{
		Assignments: []model.Assignment{},
	}

	asg, err := CreateAssignment(book, "test", 1, 0, 0, 0, "tag1", "note")
	if err != nil {
		t.Fatalf("CreateAssignment() returned error: %v", err)
	}

	if asg.Key != 1 {
		t.Errorf("Key = %d, want 1", asg.Key)
	}

	if asg.Search != "test" {
		t.Errorf("Search = %q, want %q", asg.Search, "test")
	}

	if len(book.Assignments) != 1 {
		t.Errorf("book.Assignments len = %d, want 1", len(book.Assignments))
	}
}