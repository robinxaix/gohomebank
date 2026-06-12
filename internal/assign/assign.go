package assign

import (
	"fmt"
	"strings"

	"github.com/robinxaix/gohomebank/internal/model"
)

// ApplyAssignments applies auto-assignment rules to a transaction.
// Returns true if any rule matched and modified the transaction.
func ApplyAssignments(book *model.Book, txn *model.Transaction) (bool, error) {
	if book == nil || txn == nil {
		return false, fmt.Errorf("book or transaction is nil")
	}

	for _, asg := range book.Assignments {
		if matchAssignment(asg, txn) {
			applyAssignment(asg, txn, book)
			return true, nil
		}
	}

	return false, nil
}

// ApplyAssignmentsToAll applies auto-assignment rules to all transactions in the book.
func ApplyAssignmentsToAll(book *model.Book) (int, error) {
	if book == nil {
		return 0, fmt.Errorf("book is nil")
	}

	count := 0
	for i := range book.Transactions {
		matched, err := ApplyAssignments(book, &book.Transactions[i])
		if err != nil {
			return count, err
		}
		if matched {
			count++
		}
	}

	return count, nil
}

// matchAssignment checks if a transaction matches an assignment rule.
func matchAssignment(asg model.Assignment, txn *model.Transaction) bool {
	if asg.Search == "" {
		return false
	}

	searchLower := strings.ToLower(asg.Search)

	switch asg.Field {
	case 0: // match payee
		payee := ""
		if txn.PayeeID != 0 {
			payee = txn.Memo
		}
		return strings.Contains(strings.ToLower(payee), searchLower)

	case 1: // match memo
		return strings.Contains(strings.ToLower(txn.Memo), searchLower)

	case 2: // match payee or memo
		payee := ""
		if txn.PayeeID != 0 {
			payee = txn.Memo
		}
		return strings.Contains(strings.ToLower(payee), searchLower) ||
			strings.Contains(strings.ToLower(txn.Memo), searchLower)

	default:
		return strings.Contains(strings.ToLower(txn.Memo), searchLower)
	}
}

// applyAssignment applies an assignment rule to a transaction.
func applyAssignment(asg model.Assignment, txn *model.Transaction, book *model.Book) {
	if asg.PayeeID != 0 && book.PayeeByKey(asg.PayeeID) != nil {
		txn.PayeeID = asg.PayeeID
	}

	if asg.CategoryID != 0 && book.CategoryByKey(asg.CategoryID) != nil {
		txn.CategoryID = asg.CategoryID
	}

	if asg.Paymode != 0 && asg.Paymode != model.PAYMODE_NONE {
		txn.Paymode = asg.Paymode
	}

	if asg.Tags != "" {
		if txn.Tags == "" {
			txn.Tags = asg.Tags
		} else {
			txn.Tags = txn.Tags + "," + asg.Tags
		}
	}

	if asg.Notes != "" && txn.Memo == "" {
		txn.Memo = asg.Notes
	}

	if asg.Amount != "" {
		txn.Amount = asg.Amount
	}
}

// AssignmentMatch provides detailed information about a matched assignment.
type AssignmentMatch struct {
	AssignmentID int
	Search       string
	Field        int
	PayeeID      int
	PayeeName    string
	CategoryID   int
	CategoryName string
	Paymode      int
	Tags         string
}

// FindMatchingAssignments returns all assignments that would match a transaction.
func FindMatchingAssignments(book *model.Book, txn *model.Transaction) ([]AssignmentMatch, error) {
	if book == nil || txn == nil {
		return nil, fmt.Errorf("book or transaction is nil")
	}

	var matches []AssignmentMatch
	for _, asg := range book.Assignments {
		if matchAssignment(asg, txn) {
			matches = append(matches, AssignmentMatch{
				AssignmentID: asg.Key,
				Search:       asg.Search,
				Field:        asg.Field,
				PayeeID:      asg.PayeeID,
				PayeeName:    payeeName(book, asg.PayeeID),
				CategoryID:   asg.CategoryID,
				CategoryName: categoryName(book, asg.CategoryID),
				Paymode:      asg.Paymode,
				Tags:         asg.Tags,
			})
		}
	}

	return matches, nil
}

func payeeName(book *model.Book, payeeID int) string {
	pay := book.PayeeByKey(payeeID)
	if pay == nil {
		return ""
	}
	return pay.Name
}

func categoryName(book *model.Book, categoryID int) string {
	cat := book.CategoryByKey(categoryID)
	if cat == nil {
		return ""
	}
	return cat.Name
}

// CreateAssignment creates a new assignment rule in the book.
func CreateAssignment(book *model.Book, search string, field int, payeeID int, categoryID int,
	paymode int, tags string, notes string) (*model.Assignment, error) {

	if book == nil {
		return nil, fmt.Errorf("book is nil")
	}

	maxKey := 0
	for _, asg := range book.Assignments {
		if asg.Key > maxKey {
			maxKey = asg.Key
		}
	}

	asg := model.Assignment{
		Key:        maxKey + 1,
		Flags:      0,
		Position:   len(book.Assignments) + 1,
		Field:      field,
		Search:     search,
		Notes:      notes,
		PayeeID:    payeeID,
		CategoryID: categoryID,
		Paymode:    paymode,
		Tags:       tags,
	}

	book.Assignments = append(book.Assignments, asg)
	return &book.Assignments[len(book.Assignments)-1], nil
}