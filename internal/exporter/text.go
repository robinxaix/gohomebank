package exporter

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/robinxaix/gohomebank/internal/model"
)

func WriteTransactionsText(w io.Writer, book *model.Book) error {
	accountNames := accountNameMap(book.Accounts)
	payeeNames := payeeNameMap(book.Payees)
	categoryNames := categoryNameMap(book.Categories)

	return writeTransactionsTextRows(w, book, accountNames, payeeNames, categoryNames, false)
}

func WriteTransactionsTextExpandedSplits(w io.Writer, book *model.Book) error {
	accountNames := accountNameMap(book.Accounts)
	payeeNames := payeeNameMap(book.Payees)
	categoryNames := categoryNameMap(book.Categories)

	return writeTransactionsTextRows(w, book, accountNames, payeeNames, categoryNames, true)
}

func WriteTransactionsTextFormatted(w io.Writer, book *model.Book) error {
	accountNames := accountNameMap(book.Accounts)
	payeeNames := payeeNameMap(book.Payees)
	categoryNames := categoryNameMap(book.Categories)

	if _, err := fmt.Fprintln(w, strings.Join(transactionCSVHeader(), "\t")); err != nil {
		return err
	}

	for _, transaction := range book.Transactions {
		row := transactionCSVRow(transaction, transaction.CategoryID, formattedAmountText(transaction), transaction.Memo, accountNames, payeeNames, categoryNames)
		row[0] = formattedDateText(transaction.Date)
		row[11] = formattedXferAmountText(transaction)
		if _, err := fmt.Fprintln(w, strings.Join(row, "\t")); err != nil {
			return err
		}
	}

	return nil
}

func WriteTransactionsTextFormattedExpandedSplits(w io.Writer, book *model.Book) error {
	accountNames := accountNameMap(book.Accounts)
	payeeNames := payeeNameMap(book.Payees)
	categoryNames := categoryNameMap(book.Categories)

	if _, err := fmt.Fprintln(w, strings.Join(transactionCSVHeader(), "\t")); err != nil {
		return err
	}

	for _, transaction := range book.Transactions {
		if len(transaction.Splits) == 0 {
			row := transactionCSVRow(transaction, transaction.CategoryID, formattedAmountText(transaction), transaction.Memo, accountNames, payeeNames, categoryNames)
			row[0] = formattedDateText(transaction.Date)
			row[11] = formattedXferAmountText(transaction)
			if _, err := fmt.Fprintln(w, strings.Join(row, "\t")); err != nil {
				return err
			}
			continue
		}

		for _, split := range transaction.Splits {
			amount := split.ParsedAmount.String()
			if split.Amount != "" {
				amount = split.Amount
			}
			row := transactionCSVRow(transaction, split.CategoryID, amount, split.Memo, accountNames, payeeNames, categoryNames)
			row[0] = formattedDateText(transaction.Date)
			row[11] = formattedXferAmountText(transaction)
			if _, err := fmt.Fprintln(w, strings.Join(row, "\t")); err != nil {
				return err
			}
		}
	}

	return nil
}

func writeTransactionsTextRows(w io.Writer, book *model.Book, accountNames map[int]string, payeeNames map[int]string, categoryNames map[int]string, expandSplits bool) error {
	if _, err := fmt.Fprintln(w, strings.Join(transactionCSVHeader(), "\t")); err != nil {
		return err
	}

	for _, transaction := range book.Transactions {
		if !expandSplits || len(transaction.Splits) == 0 {
			row := transactionCSVRow(transaction, transaction.CategoryID, transaction.ParsedAmount.String(), transaction.Memo, accountNames, payeeNames, categoryNames)
			if _, err := fmt.Fprintln(w, strings.Join(row, "\t")); err != nil {
				return err
			}
			continue
		}

		for _, split := range transaction.Splits {
			amount := split.ParsedAmount.String()
			if split.Amount != "" {
				amount = split.Amount
			}
			row := transactionCSVRow(transaction, split.CategoryID, amount, split.Memo, accountNames, payeeNames, categoryNames)
			if _, err := fmt.Fprintln(w, strings.Join(row, "\t")); err != nil {
				return err
			}
		}
	}

	return nil
}

func formattedDateText(ordinal int) string {
	if ordinal <= 0 {
		return ""
	}
	date := time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, ordinal-1)
	return date.Format("2006-01-02")
}

func formattedAmountText(transaction model.Transaction) string {
	return transaction.ParsedAmount.String()
}

func formattedXferAmountText(transaction model.Transaction) string {
	if transaction.DstAccountID == 0 {
		return ""
	}
	return transaction.ParsedXferAmount.String()
}
