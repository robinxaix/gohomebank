package app

import (
	"fmt"
	"sort"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/report"
)

func GetTransactions(filter *report.TransactionFilter) ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	var txnFilter report.TransactionFilter
	if filter != nil {
		txnFilter = *filter
	}

	transactions := report.FilterTransactions(currentBook.Transactions, txnFilter)

	// Ensure results are sorted by date descending
	sort.Slice(transactions, func(i, j int) bool {
		return transactions[i].Date > transactions[j].Date
	})

	result := make([]map[string]interface{}, 0, len(transactions))
	for i, txn := range transactions {
		result = append(result, map[string]interface{}{
			"index":           i,
			"date":            txn.Date,
			"amount":          txn.ParsedAmount.String(),
			"accountID":       txn.AccountID,
			"dstAccountID":    txn.DstAccountID,
			"paymode":         txn.Paymode,
			"status":          txn.Status,
			"flags":           txn.Flags,
			"payeeID":         txn.PayeeID,
			"categoryID":      txn.CategoryID,
			"memo":            txn.Memo,
			"number":          txn.Number,
			"tags":            txn.Tags,
			"hasSplits":       len(txn.Splits) > 0,
			"splitCount":      len(txn.Splits),
		})
	}
	return result, nil
}

func GetTransactionsByAccount(accountID int) ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	indexed := GetTransactionsByAccountIndexed(accountID)
	result := make([]map[string]interface{}, 0, len(indexed))
	for i, txn := range indexed {
		result = append(result, map[string]interface{}{
			"index":           i,
			"date":            txn.Date,
			"amount":          txn.ParsedAmount.String(),
			"accountID":       txn.AccountID,
			"dstAccountID":    txn.DstAccountID,
			"paymode":         txn.Paymode,
			"status":          txn.Status,
			"flags":           txn.Flags,
			"payeeID":         txn.PayeeID,
			"categoryID":      txn.CategoryID,
			"memo":            txn.Memo,
			"number":          txn.Number,
			"tags":            txn.Tags,
			"hasSplits":       len(txn.Splits) > 0,
			"splitCount":      len(txn.Splits),
		})
	}
	return result, nil
}

func GetTransactionByIndex(index int) (map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	if index < 0 || index >= len(currentBook.Transactions) {
		return nil, fmt.Errorf("invalid transaction index")
	}

	txn := currentBook.Transactions[index]
	splits := make([]map[string]interface{}, 0, len(txn.Splits))
	for j, split := range txn.Splits {
		splits = append(splits, map[string]interface{}{
			"index":      j,
			"categoryID": split.CategoryID,
			"amount":     split.ParsedAmount.String(),
			"memo":       split.Memo,
			"position":   split.Position,
		})
	}

	return map[string]interface{}{
		"index":           index,
		"date":            txn.Date,
		"amount":          txn.ParsedAmount.String(),
		"accountID":       txn.AccountID,
		"dstAccountID":    txn.DstAccountID,
		"paymode":         txn.Paymode,
		"status":          txn.Status,
		"flags":           txn.Flags,
		"payeeID":         txn.PayeeID,
		"categoryID":      txn.CategoryID,
		"memo":            txn.Memo,
		"number":          txn.Number,
		"tags":            txn.Tags,
		"splits":           splits,
		"hasSplits":       len(txn.Splits) > 0,
		"splitCount":      len(txn.Splits),
	}, nil
}

func AddTransaction(data map[string]interface{}) (int, error) {
	if currentBook == nil {
		return 0, fmt.Errorf("no book loaded")
	}

	amount := stringFromMap(data, "amount")
	txn := model.Transaction{
		Date:         intFromMap(data, "date"),
		AccountID:    intFromMap(data, "accountID"),
		DstAccountID: intFromMap(data, "dstAccountID"),
		Paymode:      intFromMap(data, "paymode"),
		Status:       intFromMap(data, "status"),
		Flags:        intFromMap(data, "flags"),
		PayeeID:      intFromMap(data, "payeeID"),
		CategoryID:   intFromMap(data, "categoryID"),
		Memo:         stringFromMap(data, "memo"),
		Number:       stringFromMap(data, "number"),
		Tags:         stringFromMap(data, "tags"),
		Amount:       amount,
	}

	currentBook.Transactions = append(currentBook.Transactions, txn)
	MarkDirty()
	return len(currentBook.Transactions) - 1, nil
}

func UpdateTransaction(index int, data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	if index < 0 || index >= len(currentBook.Transactions) {
		return fmt.Errorf("invalid transaction index")
	}

	txn := &currentBook.Transactions[index]
	txn.Date = intFromMap(data, "date")
	txn.AccountID = intFromMap(data, "accountID")
	txn.DstAccountID = intFromMap(data, "dstAccountID")
	txn.Paymode = intFromMap(data, "paymode")
	txn.Status = intFromMap(data, "status")
	txn.Flags = intFromMap(data, "flags")
	txn.PayeeID = intFromMap(data, "payeeID")
	txn.CategoryID = intFromMap(data, "categoryID")
	txn.Memo = stringFromMap(data, "memo")
	txn.Number = stringFromMap(data, "number")
	txn.Tags = stringFromMap(data, "tags")
	if amount, ok := data["amount"]; ok {
		txn.Amount = amount.(string)
	}

	MarkDirty()
	return nil
}

func DeleteTransaction(index int) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	if index < 0 || index >= len(currentBook.Transactions) {
		return fmt.Errorf("invalid transaction index")
	}

	currentBook.Transactions = append(currentBook.Transactions[:index], currentBook.Transactions[index+1:]...)
	MarkDirty()
	return nil
}

func ToggleTransactionStatus(index int) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	if index < 0 || index >= len(currentBook.Transactions) {
		return fmt.Errorf("invalid transaction index")
	}

	txn := &currentBook.Transactions[index]
	txn.Status = (txn.Status + 1) % 4
	MarkDirty()
	return nil
}

func GetSplits(index int) ([]map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	if index < 0 || index >= len(currentBook.Transactions) {
		return nil, fmt.Errorf("invalid transaction index")
	}

	txn := currentBook.Transactions[index]
	splits := make([]map[string]interface{}, 0, len(txn.Splits))
	for i, split := range txn.Splits {
		splits = append(splits, map[string]interface{}{
			"index":      i,
			"categoryID": split.CategoryID,
			"amount":     split.ParsedAmount.String(),
			"memo":       split.Memo,
			"position":   split.Position,
		})
	}
	return splits, nil
}

func AddSplit(index int, data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	if index < 0 || index >= len(currentBook.Transactions) {
		return fmt.Errorf("invalid transaction index")
	}

	amount := stringFromMap(data, "amount")
	split := model.Split{
		CategoryID: intFromMap(data, "categoryID"),
		Amount:     amount,
		Memo:       stringFromMap(data, "memo"),
		Position:   intFromMap(data, "position"),
	}

	currentBook.Transactions[index].Splits = append(currentBook.Transactions[index].Splits, split)
	MarkDirty()
	return nil
}

func UpdateSplit(index int, splitIndex int, data map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	if index < 0 || index >= len(currentBook.Transactions) {
		return fmt.Errorf("invalid transaction index")
	}

	txn := &currentBook.Transactions[index]
	if splitIndex < 0 || splitIndex >= len(txn.Splits) {
		return fmt.Errorf("invalid split index")
	}

	split := &txn.Splits[splitIndex]
	split.CategoryID = intFromMap(data, "categoryID")
	split.Memo = stringFromMap(data, "memo")
	split.Position = intFromMap(data, "position")
	if amount, ok := data["amount"]; ok {
		split.Amount = amount.(string)
	}

	MarkDirty()
	return nil
}

func DeleteSplit(index int, splitIndex int) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}

	if index < 0 || index >= len(currentBook.Transactions) {
		return fmt.Errorf("invalid transaction index")
	}

	txn := &currentBook.Transactions[index]
	if splitIndex < 0 || splitIndex >= len(txn.Splits) {
		return fmt.Errorf("invalid split index")
	}

	txn.Splits = append(txn.Splits[:splitIndex], txn.Splits[splitIndex+1:]...)
	MarkDirty()
	return nil
}

func AddTransfer(data map[string]interface{}) (int, error) {
	if currentBook == nil {
		return 0, fmt.Errorf("no book loaded")
	}

	srcAccountID := intFromMap(data, "srcAccountID")
	dstAccountID := intFromMap(data, "dstAccountID")
	amount := stringFromMap(data, "amount")
	date := intFromMap(data, "date")
	payeeID := intFromMap(data, "payeeID")
	memo := stringFromMap(data, "memo")
	number := stringFromMap(data, "number")
	tags := stringFromMap(data, "tags")

	srcTxn := model.Transaction{
		Date:         date,
		AccountID:    srcAccountID,
		DstAccountID: dstAccountID,
		Paymode:      0,
		Status:       0,
		Flags:        model.OF_INTXFER,
		PayeeID:      payeeID,
		CategoryID:   0,
		Memo:         memo,
		Number:       number,
		Tags:         tags,
		Amount:       "-" + amount,
	}

	dstTxn := model.Transaction{
		Date:         date,
		AccountID:    dstAccountID,
		DstAccountID: srcAccountID,
		Paymode:      0,
		Status:       0,
		Flags:        model.OF_INTXFER,
		PayeeID:      payeeID,
		CategoryID:   0,
		Memo:         memo,
		Number:       number,
		Tags:         tags,
		Amount:       amount,
	}

	currentBook.Transactions = append(currentBook.Transactions, srcTxn, dstTxn)
	model.XferLinkConsistency(currentBook, &model.ConsistencyReport{})
	MarkDirty()
	return len(currentBook.Transactions) - 2, nil
}
