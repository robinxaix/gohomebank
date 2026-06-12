package report

import (
	"fmt"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

type TransactionReportRow struct {
	Date                   int
	AccountID              int
	AccountName            string
	DestinationAccountID   int
	DestinationAccountName string
	PayeeID                int
	PayeeName              string
	CategoryID             int
	CategoryName           string
	Amount                 money.Amount
	HasDestinationAmount   bool
	DestinationAmount      money.Amount
	Paymode                int
	Status                 int
	Memo                   string
	Tags                   string
}

func TransactionRows(book *model.Book, filter TransactionFilter) []TransactionReportRow {
	if book == nil {
		return nil
	}

	transactions := FilterTransactions(book.Transactions, filter)
	accountNames := namesByAccountID(book.Accounts)
	payeeNames := namesByPayeeID(book.Payees)
	categoryNames := namesByCategoryID(book.Categories)

	rows := make([]TransactionReportRow, 0, len(transactions))
	for _, transaction := range transactions {
		rows = append(rows, transactionReportRow(transaction, transaction.CategoryID, transaction.ParsedAmount, transaction.Memo, accountNames, payeeNames, categoryNames))
	}

	return rows
}

func TransactionRowsExpandedSplits(book *model.Book, filter TransactionFilter) []TransactionReportRow {
	if book == nil {
		return nil
	}

	transactions := FilterTransactions(book.Transactions, filter)
	accountNames := namesByAccountID(book.Accounts)
	payeeNames := namesByPayeeID(book.Payees)
	categoryNames := namesByCategoryID(book.Categories)

	rows := make([]TransactionReportRow, 0, len(transactions))
	for _, transaction := range transactions {
		if len(transaction.Splits) == 0 {
			rows = append(rows, transactionReportRow(transaction, transaction.CategoryID, transaction.ParsedAmount, transaction.Memo, accountNames, payeeNames, categoryNames))
			continue
		}

		for _, split := range transaction.Splits {
			rows = append(rows, transactionReportRow(transaction, split.CategoryID, split.ParsedAmount, split.Memo, accountNames, payeeNames, categoryNames))
		}
	}

	return rows
}

func transactionReportRow(transaction model.Transaction, categoryID int, amount money.Amount, memo string, accountNames map[int]string, payeeNames map[int]string, categoryNames map[int]string) TransactionReportRow {
	return TransactionReportRow{
		Date:                   transaction.Date,
		AccountID:              transaction.AccountID,
		AccountName:            lookupReportName(accountNames, transaction.AccountID),
		DestinationAccountID:   transaction.DstAccountID,
		DestinationAccountName: lookupReportName(accountNames, transaction.DstAccountID),
		PayeeID:                transaction.PayeeID,
		PayeeName:              lookupReportName(payeeNames, transaction.PayeeID),
		CategoryID:             categoryID,
		CategoryName:           lookupReportName(categoryNames, categoryID),
		Amount:                 amount,
		HasDestinationAmount:   transaction.DstAccountID != 0,
		DestinationAmount:      transaction.ParsedXferAmount,
		Paymode:                transaction.Paymode,
		Status:                 transaction.Status,
		Memo:                   memo,
		Tags:                   transaction.Tags,
	}
}

func TransactionRowsInBaseCurrency(book *model.Book, filter TransactionFilter) ([]TransactionReportRow, error) {
	if book == nil {
		return nil, nil
	}

	rows := TransactionRows(book, filter)
	if err := convertTransactionRowsToBaseCurrency(book, rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func TransactionRowsExpandedSplitsInBaseCurrency(book *model.Book, filter TransactionFilter) ([]TransactionReportRow, error) {
	if book == nil {
		return nil, nil
	}

	rows := TransactionRowsExpandedSplits(book, filter)
	if err := convertTransactionRowsToBaseCurrency(book, rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func convertTransactionRowsToBaseCurrency(book *model.Book, rows []TransactionReportRow) error {
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)
	for index, row := range rows {
		amount, err := AmountToBaseCurrency(book, row.Amount, accountCurrencyIDs[row.AccountID])
		if err != nil {
			return fmt.Errorf("transaction account %d date %d: %w", row.AccountID, row.Date, err)
		}
		rows[index].Amount = amount
		if row.HasDestinationAmount {
			destinationAmount, err := AmountToBaseCurrency(book, row.DestinationAmount, accountCurrencyIDs[row.DestinationAccountID])
			if err != nil {
				return fmt.Errorf("transaction destination account %d date %d: %w", row.DestinationAccountID, row.Date, err)
			}
			rows[index].DestinationAmount = destinationAmount
		}
	}
	return nil
}

func namesByAccountID(accounts []model.Account) map[int]string {
	names := map[int]string{}
	for _, account := range accounts {
		names[account.Key] = account.Name
	}
	return names
}

func namesByPayeeID(payees []model.Payee) map[int]string {
	names := map[int]string{}
	for _, payee := range payees {
		names[payee.Key] = payee.Name
	}
	return names
}

func namesByCategoryID(categories []model.Category) map[int]string {
	names := map[int]string{}
	for _, category := range categories {
		names[category.Key] = category.Name
	}
	return names
}

func lookupReportName(names map[int]string, id int) string {
	if id == 0 {
		return ""
	}
	if name := names[id]; name != "" {
		return name
	}
	return fmt.Sprintf("%d", id)
}
