package exporter

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"github.com/robinxaix/gohomebank/internal/model"
)

func WriteTransactionsCSV(w io.Writer, book *model.Book) error {
	return writeTransactionsCSVWithSeparator(w, book, ',', false)
}

func WriteTransactionsCSVWithSeparator(w io.Writer, book *model.Book, separator rune, expandSplits bool) error {
	return writeTransactionsCSVWithSeparator(w, book, separator, expandSplits)
}

func WriteTransactionsCSVExpandedSplits(w io.Writer, book *model.Book) error {
	return writeTransactionsCSVWithSeparator(w, book, ',', true)
}

func WriteTransactionsCSVWithSeparatorExpanded(w io.Writer, book *model.Book, separator rune) error {
	return writeTransactionsCSVWithSeparator(w, book, separator, true)
}

func writeTransactionsCSVWithSeparator(w io.Writer, book *model.Book, separator rune, expandSplits bool) error {
	writer := csv.NewWriter(w)
	writer.Comma = separator
	if err := writer.Write(transactionCSVHeader()); err != nil {
		return err
	}

	accountNames := accountNameMap(book.Accounts)
	payeeNames := payeeNameMap(book.Payees)
	categoryNames := categoryNameMap(book.Categories)

	for _, transaction := range book.Transactions {
		if expandSplits && len(transaction.Splits) > 0 {
			for _, split := range transaction.Splits {
				amount := split.ParsedAmount.String()
				if split.Amount != "" {
					amount = split.Amount
				}
				row := transactionCSVRow(transaction, split.CategoryID, amount, split.Memo, accountNames, payeeNames, categoryNames)
				if err := writer.Write(row); err != nil {
					return err
				}
			}
			continue
		}

		row := transactionCSVRow(transaction, transaction.CategoryID, transaction.ParsedAmount.String(), transaction.Memo, accountNames, payeeNames, categoryNames)
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	writer.Flush()
	return writer.Error()
}

func transactionCSVRow(transaction model.Transaction, categoryID int, amount string, memo string, accountNames map[int]string, payeeNames map[int]string, categoryNames map[int]string) []string {
	return []string{
		strconv.Itoa(transaction.Date),
		lookupName(accountNames, transaction.AccountID),
		lookupName(payeeNames, transaction.PayeeID),
		lookupName(categoryNames, categoryID),
		amount,
		strconv.Itoa(transaction.Paymode),
		strconv.Itoa(transaction.Status),
		memo,
		transaction.Tags,
		transaction.Number,
		lookupName(accountNames, transaction.DstAccountID),
		transactionXferAmount(transaction),
	}
}

func transactionCSVHeader() []string {
	return []string{"date", "account", "payee", "category", "amount", "paymode", "status", "memo", "tags", "number", "destination_account", "destination_amount"}
}

func transactionXferAmount(transaction model.Transaction) string {
	if transaction.XferAmount != "" {
		return transaction.XferAmount
	}
	if transaction.DstAccountID == 0 {
		return ""
	}
	return transaction.ParsedXferAmount.String()
}

func accountNameMap(accounts []model.Account) map[int]string {
	names := map[int]string{}
	for _, account := range accounts {
		names[account.Key] = account.Name
	}
	return names
}

func payeeNameMap(payees []model.Payee) map[int]string {
	names := map[int]string{}
	for _, payee := range payees {
		names[payee.Key] = payee.Name
	}
	return names
}

func categoryNameMap(categories []model.Category) map[int]string {
	names := map[int]string{}
	for _, category := range categories {
		names[category.Key] = category.Name
	}
	return names
}

func lookupName(names map[int]string, id int) string {
	if id == 0 {
		return ""
	}
	name := names[id]
	if name != "" {
		return name
	}
	return fmt.Sprintf("%d", id)
}
