package exporter

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/robinxaix/gohomebank/internal/model"
)

// WriteQIFAccount writes all transactions for a single account in QIF format.
func WriteQIFAccount(w io.Writer, book *model.Book, accountID int) error {
	account, ok := accountByID(book.Accounts, accountID)
	if !ok {
		return fmt.Errorf("account %d not found", accountID)
	}

	if _, err := fmt.Fprintf(w, "!Type:%s\n", qifAccountType(account.Type)); err != nil {
		return err
	}

	return writeQIFTransactions(w, book, accountID, false)
}

// WriteQIFAllAccounts writes all accounts in QIF format with !Account blocks.
func WriteQIFAllAccounts(w io.Writer, book *model.Book) error {
	for _, account := range book.Accounts {
		qifType := qifAccountType(account.Type)

		// Account header block
		if _, err := fmt.Fprintln(w, "!Account"); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "N%s\n", account.Name); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "T%s\n", qifType); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(w, "^"); err != nil {
			return err
		}

		// Transaction data block
		if _, err := fmt.Fprintf(w, "!Type:%s\n", qifType); err != nil {
			return err
		}
		if err := writeQIFTransactions(w, book, account.Key, true); err != nil {
			return err
		}
	}
	return nil
}

func writeQIFTransactions(w io.Writer, book *model.Book, accountID int, allxfer bool) error {
	accountNames := accountNameMap(book.Accounts)
	payeeNames := payeeNameMap(book.Payees)

	for _, txn := range book.Transactions {
		if txn.AccountID != accountID {
			continue
		}
		// Skip positive-amount internal transfers to avoid double-counting
		if !allxfer && txn.DstAccountID != 0 && txn.ParsedAmount.MinorUnits() > 0 {
			continue
		}
		if err := writeQIFTransaction(w, txn, accountNames, payeeNames, book.Categories); err != nil {
			return err
		}
	}
	return nil
}

func writeQIFTransaction(w io.Writer, txn model.Transaction, accountNames map[int]string, payeeNames map[int]string, categories []model.Category) error {
	// D - Date
	if _, err := fmt.Fprintf(w, "D%s\n", qifDate(txn.Date)); err != nil {
		return err
	}

	// T - Amount
	if _, err := fmt.Fprintf(w, "T%s\n", txn.ParsedAmount.String()); err != nil {
		return err
	}

	// C - Status
	switch txn.Status {
	case 1:
		if _, err := fmt.Fprintln(w, "Cc"); err != nil {
			return err
		}
	case 2:
		if _, err := fmt.Fprintln(w, "CR"); err != nil {
			return err
		}
	}

	// N - Check number (only for paymode 1)
	if txn.Paymode == 1 && txn.Number != "" {
		if _, err := fmt.Fprintf(w, "N%s\n", txn.Number); err != nil {
			return err
		}
	}

	// P - Payee
	if txn.PayeeID != 0 {
		if _, err := fmt.Fprintf(w, "P%s\n", lookupName(payeeNames, txn.PayeeID)); err != nil {
			return err
		}
	}

	// M - Memo
	if txn.Memo != "" {
		if _, err := fmt.Fprintf(w, "M%s\n", txn.Memo); err != nil {
			return err
		}
	}

	// L - Category or transfer
	if txn.DstAccountID != 0 {
		if _, err := fmt.Fprintf(w, "L[%s]\n", lookupName(accountNames, txn.DstAccountID)); err != nil {
			return err
		}
	} else {
		fullName := categoryFullName(categories, txn.CategoryID)
		if fullName != "" {
			if _, err := fmt.Fprintf(w, "L%s\n", fullName); err != nil {
				return err
			}
		}
	}

	// Splits
	for _, split := range txn.Splits {
		// S - Split category
		fullName := categoryFullName(categories, split.CategoryID)
		if fullName != "" {
			if _, err := fmt.Fprintf(w, "S%s\n", fullName); err != nil {
				return err
			}
		}

		// E - Split memo
		if split.Memo != "" {
			if _, err := fmt.Fprintf(w, "E%s\n", split.Memo); err != nil {
				return err
			}
		}

		// $ - Split amount
		if _, err := fmt.Fprintf(w, "$%s\n", split.ParsedAmount.String()); err != nil {
			return err
		}
	}

	// Record separator
	if _, err := fmt.Fprintln(w, "^"); err != nil {
		return err
	}

	return nil
}

func qifAccountType(accountType int) string {
	switch accountType {
	case 1:
		return "Bank"
	case 2:
		return "Cash"
	case 3:
		return "Oth A"
	case 4:
		return "CCard"
	case 5:
		return "Oth L"
	default:
		return "Bank"
	}
}

func qifDate(ordinal int) string {
	if ordinal <= 0 {
		return ""
	}
	date := time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, ordinal-1)
	return date.Format("2006-01-02")
}

func categoryFullName(categories []model.Category, categoryID int) string {
	if categoryID == 0 {
		return ""
	}
	var parts []string
	visited := map[int]bool{}
	current := categoryID
	for current != 0 {
		if visited[current] {
			break
		}
		visited[current] = true
		var found *model.Category
		for i := range categories {
			if categories[i].Key == current {
				found = &categories[i]
				break
			}
		}
		if found == nil {
			break
		}
		parts = append([]string{found.Name}, parts...)
		current = found.ParentID
	}
	return strings.Join(parts, ":")
}
