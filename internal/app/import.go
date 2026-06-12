package app

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/robinxaix/gohomebank/internal/importer"
	"github.com/robinxaix/gohomebank/internal/model"
)

func ImportFile(filePath string, accountID int, payeeID int, categoryID int) (map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	fileType, err := importer.DetectFileType(file)
	if err != nil {
		return nil, fmt.Errorf("failed to detect file type: %w", err)
	}

	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		return nil, fmt.Errorf("failed to seek file: %w", err)
	}

	var importedCount, skippedCount, errorCount int

	switch fileType {
	case importer.FileTypeOFX:
		transactions, err := importer.ReadOFXTransactions(file, currentBook.BaseCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("failed to read OFX file: %w", err)
		}
		importedCount, skippedCount, errorCount, err = applyOFXTransactions(transactions, accountID, payeeID, categoryID)
		if err != nil {
			return nil, fmt.Errorf("failed to apply OFX transactions: %w", err)
		}

	case importer.FileTypeQIF:
		transactions, err := importer.ReadQIFTransactions(file, currentBook.BaseCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("failed to read QIF file: %w", err)
		}
		csvRows, err := importer.QIFTransactionsToCSVRows(transactions)
		if err != nil {
			return nil, fmt.Errorf("failed to convert QIF to CSV: %w", err)
		}
		importedCount, skippedCount, errorCount, err = applyCSVTransactions(csvRows, accountID, payeeID, categoryID)
		if err != nil {
			return nil, fmt.Errorf("failed to apply QIF transactions: %w", err)
		}

	case importer.FileTypeCSV:
		transactions, err := importer.ReadTransactionsCSV(file, currentBook.BaseCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV file: %w", err)
		}
		importedCount, skippedCount, errorCount, err = applyCSVTransactions(transactions, accountID, payeeID, categoryID)
		if err != nil {
			return nil, fmt.Errorf("failed to apply CSV transactions: %w", err)
		}

	default:
		return nil, fmt.Errorf("unsupported file type: %s", fileType)
	}

	if importedCount > 0 {
		MarkDirty()
	}

	return map[string]interface{}{
		"imported": importedCount,
		"skipped":  skippedCount,
		"errors":   errorCount,
		"fileType": fileType.String(),
	}, nil
}

func applyOFXTransactions(transactions []importer.OFXTransactionRow, accountID int, payeeID int, categoryID int) (int, int, int, error) {
	importedCount := 0
	skippedCount := 0
	errorCount := 0

	for _, row := range transactions {
		data := map[string]interface{}{
			"date":       dateStringToOrdinal(row.Date),
			"amount":     row.Amount.String(),
			"accountID":  accountID,
			"payeeID":    findOrCreatePayee(row.Payee),
			"categoryID": findOrCreateCategory(row.Category),
			"memo":       row.Memo,
			"number":     row.Number,
			"paymode":    row.Paymode,
		}

		if payeeID > 0 {
			data["payeeID"] = payeeID
		}
		if categoryID > 0 {
			data["categoryID"] = categoryID
		}

		_, err := AddTransaction(data)
		if err != nil {
			errorCount++
			continue
		}
		importedCount++
	}

	return importedCount, skippedCount, errorCount, nil
}

func applyCSVTransactions(transactions []importer.TransactionCSVRow, accountID int, payeeID int, categoryID int) (int, int, int, error) {
	importedCount := 0
	skippedCount := 0
	errorCount := 0

	for _, row := range transactions {
		data := map[string]interface{}{
			"date":       row.Date,
			"amount":     row.Amount.String(),
			"accountID":  accountID,
			"payeeID":    findOrCreatePayee(row.Payee),
			"categoryID": findOrCreateCategory(row.Category),
			"memo":       row.Memo,
			"number":     row.Number,
			"tags":       row.Tags,
			"paymode":    row.Paymode,
			"status":     row.Status,
		}

		if row.HasDestinationAmount {
			data["dstAccountID"] = findOrCreateAccount(row.DestinationAccount)
			data["xferAmount"] = row.DestinationAmount.String()
		}

		if payeeID > 0 {
			data["payeeID"] = payeeID
		}
		if categoryID > 0 {
			data["categoryID"] = categoryID
		}

		_, err := AddTransaction(data)
		if err != nil {
			errorCount++
			continue
		}
		importedCount++
	}

	return importedCount, skippedCount, errorCount, nil
}

func findOrCreatePayee(name string) int {
	if name == "" {
		return 0
	}
	for _, payee := range currentBook.Payees {
		if payee.Name == name {
			return payee.Key
		}
	}
	maxKey := 0
	for _, payee := range currentBook.Payees {
		if payee.Key > maxKey {
			maxKey = payee.Key
		}
	}
	newPayee := model.Payee{
		Key:  maxKey + 1,
		Name: name,
	}
	currentBook.Payees = append(currentBook.Payees, newPayee)
	return newPayee.Key
}

func findOrCreateCategory(name string) int {
	if name == "" {
		return 0
	}
	for _, cat := range currentBook.Categories {
		if cat.Name == name {
			return cat.Key
		}
	}
	maxKey := 0
	for _, cat := range currentBook.Categories {
		if cat.Key > maxKey {
			maxKey = cat.Key
		}
	}
	newCat := model.Category{
		Key:  maxKey + 1,
		Name: name,
	}
	currentBook.Categories = append(currentBook.Categories, newCat)
	return newCat.Key
}

func findOrCreateAccount(name string) int {
	if name == "" {
		return 0
	}
	for _, acc := range currentBook.Accounts {
		if acc.Name == name {
			return acc.Key
		}
	}
	return 0
}

func dateStringToOrdinal(dateStr string) int {
	return 0
}

func DetectFileType(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	fileType, err := importer.DetectFileType(file)
	if err != nil {
		return "", fmt.Errorf("failed to detect file type: %w", err)
	}

	return fileType.String(), nil
}

func PreviewImportFile(filePath string) ([]map[string]interface{}, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	fileType, err := importer.DetectFileType(file)
	if err != nil {
		return nil, fmt.Errorf("failed to detect file type: %w", err)
	}

	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		return nil, fmt.Errorf("failed to seek file: %w", err)
	}

	var transactions []map[string]interface{}

	switch fileType {
	case importer.FileTypeOFX:
		ofxTransactions, err := importer.ReadOFXTransactions(file, 1)
		if err != nil {
			return nil, fmt.Errorf("failed to read OFX file: %w", err)
		}
		transactions = make([]map[string]interface{}, 0, len(ofxTransactions))
		for _, t := range ofxTransactions {
			transactions = append(transactions, map[string]interface{}{
				"date":   formatOFXDate(t.Date),
				"amount": t.Amount.String(),
				"payee":  t.Payee,
				"memo":   t.Memo,
				"type":   t.Type,
			})
		}

	case importer.FileTypeQIF:
		qifTransactions, err := importer.ReadQIFTransactions(file, 1)
		if err != nil {
			return nil, fmt.Errorf("failed to read QIF file: %w", err)
		}
		transactions = make([]map[string]interface{}, 0, len(qifTransactions))
		for _, t := range qifTransactions {
			transactions = append(transactions, map[string]interface{}{
				"date":     formatQIFDate(t.Date),
				"amount":   t.Amount.String(),
				"payee":    t.Payee,
				"memo":     t.Memo,
				"category": t.Category,
			})
		}

	case importer.FileTypeCSV:
		csvTransactions, err := importer.ReadTransactionsCSV(file, 1)
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV file: %w", err)
		}
		transactions = make([]map[string]interface{}, 0, len(csvTransactions))
		for _, t := range csvTransactions {
			transactions = append(transactions, map[string]interface{}{
				"date":     t.Date,
				"amount":   t.Amount.String(),
				"payee":    t.Payee,
				"memo":     t.Memo,
				"category": t.Category,
				"number":   t.Number,
			})
		}

	default:
		return nil, fmt.Errorf("unsupported file type: %s", fileType)
	}

	return transactions, nil
}

func formatOFXDate(dateStr string) string {
	return dateStr
}

func formatQIFDate(dateStr string) string {
	return dateStr
}

func PreviewImportFileContent(content string, fileName string) ([]map[string]interface{}, error) {
	fileType := detectFileTypeByName(fileName)
	if fileType == importer.FileTypeUnknown {
		return nil, fmt.Errorf("unsupported file type")
	}

	return previewContent(content, fileType)
}

func ImportFileContent(content string, fileName string, accountID int, payeeID int, categoryID int) (map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}

	fileType := detectFileTypeByName(fileName)
	if fileType == importer.FileTypeUnknown {
		return nil, fmt.Errorf("unsupported file type")
	}

	return importContent(content, fileType, accountID, payeeID, categoryID)
}

func detectFileTypeByName(fileName string) importer.FileType {
	ext := strings.ToLower(fileName)
	if idx := strings.LastIndex(ext, "."); idx != -1 {
		ext = ext[idx+1:]
	}

	switch ext {
	case "ofx":
		return importer.FileTypeOFX
	case "qif":
		return importer.FileTypeQIF
	case "csv":
		return importer.FileTypeCSV
	default:
		return importer.FileTypeUnknown
	}
}

func previewContent(content string, fileType importer.FileType) ([]map[string]interface{}, error) {
	var transactions []map[string]interface{}
	reader := strings.NewReader(content)

	switch fileType {
	case importer.FileTypeOFX:
		ofxTransactions, err := importer.ReadOFXTransactions(reader, 1)
		if err != nil {
			return nil, fmt.Errorf("failed to read OFX file: %w", err)
		}
		transactions = make([]map[string]interface{}, 0, len(ofxTransactions))
		for _, t := range ofxTransactions {
			transactions = append(transactions, map[string]interface{}{
				"date":   formatOFXDate(t.Date),
				"amount": t.Amount.String(),
				"payee":  t.Payee,
				"memo":   t.Memo,
				"type":   t.Type,
			})
		}

	case importer.FileTypeQIF:
		qifTransactions, err := importer.ReadQIFTransactions(reader, 1)
		if err != nil {
			return nil, fmt.Errorf("failed to read QIF file: %w", err)
		}
		transactions = make([]map[string]interface{}, 0, len(qifTransactions))
		for _, t := range qifTransactions {
			transactions = append(transactions, map[string]interface{}{
				"date":     formatQIFDate(t.Date),
				"amount":   t.Amount.String(),
				"payee":    t.Payee,
				"memo":     t.Memo,
				"category": t.Category,
			})
		}

	case importer.FileTypeCSV:
		csvTransactions, err := importer.ReadTransactionsCSV(reader, 1)
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV file: %w", err)
		}
		transactions = make([]map[string]interface{}, 0, len(csvTransactions))
		for _, t := range csvTransactions {
			transactions = append(transactions, map[string]interface{}{
				"date":     t.Date,
				"amount":   t.Amount.String(),
				"payee":    t.Payee,
				"memo":     t.Memo,
				"category": t.Category,
				"number":   t.Number,
			})
		}

	default:
		return nil, fmt.Errorf("unsupported file type: %s", fileType)
	}

	return transactions, nil
}

func importContent(content string, fileType importer.FileType, accountID int, payeeID int, categoryID int) (map[string]interface{}, error) {
	var importedCount, skippedCount, errorCount int
	reader := strings.NewReader(content)

	switch fileType {
	case importer.FileTypeOFX:
		transactions, err := importer.ReadOFXTransactions(reader, currentBook.BaseCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("failed to read OFX file: %w", err)
		}
		importedCount, skippedCount, errorCount, err = applyOFXTransactions(transactions, accountID, payeeID, categoryID)
		if err != nil {
			return nil, fmt.Errorf("failed to apply OFX transactions: %w", err)
		}

	case importer.FileTypeQIF:
		transactions, err := importer.ReadQIFTransactions(reader, currentBook.BaseCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("failed to read QIF file: %w", err)
		}
		csvRows, err := importer.QIFTransactionsToCSVRows(transactions)
		if err != nil {
			return nil, fmt.Errorf("failed to convert QIF to CSV: %w", err)
		}
		importedCount, skippedCount, errorCount, err = applyCSVTransactions(csvRows, accountID, payeeID, categoryID)
		if err != nil {
			return nil, fmt.Errorf("failed to apply QIF transactions: %w", err)
		}

	case importer.FileTypeCSV:
		transactions, err := importer.ReadTransactionsCSV(reader, currentBook.BaseCurrencyID)
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV file: %w", err)
		}
		importedCount, skippedCount, errorCount, err = applyCSVTransactions(transactions, accountID, payeeID, categoryID)
		if err != nil {
			return nil, fmt.Errorf("failed to apply CSV transactions: %w", err)
		}

	default:
		return nil, fmt.Errorf("unsupported file type: %s", fileType)
	}

	if importedCount > 0 {
		MarkDirty()
	}

	return map[string]interface{}{
		"imported": importedCount,
		"skipped":  skippedCount,
		"errors":   errorCount,
		"fileType": fileType.String(),
	}, nil
}
