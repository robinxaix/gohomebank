package report

import (
	"fmt"

	"github.com/robinxaix/gohomebank/internal/model"
)

func TransactionRowsInCurrency(book *model.Book, filter TransactionFilter, targetCurrencyID int) ([]TransactionReportRow, error) {
	if book == nil {
		return nil, nil
	}

	rows := TransactionRows(book, filter)
	if err := convertTransactionRowsToCurrency(book, rows, targetCurrencyID); err != nil {
		return nil, err
	}
	return rows, nil
}

func TransactionRowsExpandedSplitsInCurrency(book *model.Book, filter TransactionFilter, targetCurrencyID int) ([]TransactionReportRow, error) {
	if book == nil {
		return nil, nil
	}

	rows := TransactionRowsExpandedSplits(book, filter)
	if err := convertTransactionRowsToCurrency(book, rows, targetCurrencyID); err != nil {
		return nil, err
	}
	return rows, nil
}

func convertTransactionRowsToCurrency(book *model.Book, rows []TransactionReportRow, targetCurrencyID int) error {
	accountCurrencyIDs := currencyIDsByAccountID(book.Accounts)
	for index, row := range rows {
		amount, err := AmountToCurrency(book, row.Amount, accountCurrencyIDs[row.AccountID], targetCurrencyID)
		if err != nil {
			return fmt.Errorf("transaction account %d date %d: %w", row.AccountID, row.Date, err)
		}
		rows[index].Amount = amount
		if row.HasDestinationAmount {
			destinationAmount, err := AmountToCurrency(book, row.DestinationAmount, accountCurrencyIDs[row.DestinationAccountID], targetCurrencyID)
			if err != nil {
				return fmt.Errorf("transaction destination account %d date %d: %w", row.DestinationAccountID, row.Date, err)
			}
			rows[index].DestinationAmount = destinationAmount
		}
	}
	return nil
}
