package importer

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/robinxaix/gohomebank/internal/model"
)

type ApplyTransactionsResult struct {
	TransactionsAdded int
	AccountsCreated   int
	PayeesCreated     int
	CategoriesCreated int
	DuplicatesSkipped int
}

func ApplyTransactionsCSVRows(book *model.Book, rows []TransactionCSVRow, defaultCurrencyID int) (ApplyTransactionsResult, error) {
	result := ApplyTransactionsResult{}
	accountIDs := accountIDsByName(book.Accounts)
	payeeIDs := payeeIDsByName(book.Payees)
	categoryIDs := categoryIDsByName(book.Categories)
	accountNames := accountNamesByID(book.Accounts)
	payeeNames := payeeNamesByID(book.Payees)
	categoryNames := categoryNamesByID(book.Categories)

	nextAccountID := nextAccountKey(book.Accounts)
	nextPayeeID := nextPayeeKey(book.Payees)
	nextCategoryID := nextCategoryKey(book.Categories)
	seenRows := map[string]bool{}
	for _, transaction := range book.Transactions {
		seenRows[transactionFingerprint(transaction, accountNames, payeeNames, categoryNames)] = true
	}

	for _, row := range rows {
		fingerprint := transactionCSVRowFingerprint(row)
		if seenRows[fingerprint] {
			result.DuplicatesSkipped++
			continue
		}
		seenRows[fingerprint] = true

		accountID := 0
		if row.Account != "" {
			accountKey := normalizedName(row.Account)
			existingID, ok := accountIDs[accountKey]
			if ok {
				accountID = existingID
			} else {
				accountID = nextAccountID
				nextAccountID++
				accountIDs[accountKey] = accountID
				book.Accounts = append(book.Accounts, model.Account{
					Key:        accountID,
					Name:       row.Account,
					CurrencyID: defaultCurrencyID,
				})
				result.AccountsCreated++
			}
		}

		destinationAccountID := 0
		if row.DestinationAccount != "" {
			destinationAccountKey := normalizedName(row.DestinationAccount)
			existingID, ok := accountIDs[destinationAccountKey]
			if ok {
				destinationAccountID = existingID
			} else {
				destinationAccountID = nextAccountID
				nextAccountID++
				accountIDs[destinationAccountKey] = destinationAccountID
				book.Accounts = append(book.Accounts, model.Account{
					Key:        destinationAccountID,
					Name:       row.DestinationAccount,
					CurrencyID: defaultCurrencyID,
				})
				result.AccountsCreated++
			}
		}

		payeeID := 0
		if row.Payee != "" {
			payeeKey := normalizedName(row.Payee)
			existingID, ok := payeeIDs[payeeKey]
			if ok {
				payeeID = existingID
			} else {
				payeeID = nextPayeeID
				nextPayeeID++
				payeeIDs[payeeKey] = payeeID
				book.Payees = append(book.Payees, model.Payee{Key: payeeID, Name: row.Payee})
				result.PayeesCreated++
			}
		}

		categoryID := 0
		if row.Category != "" {
			categoryKey := normalizedName(row.Category)
			existingID, ok := categoryIDs[categoryKey]
			if ok {
				categoryID = existingID
			} else {
				categoryID = nextCategoryID
				nextCategoryID++
				categoryIDs[categoryKey] = categoryID
				book.Categories = append(book.Categories, model.Category{
					Key:     categoryID,
					Name:    row.Category,
					Budgets: map[int]string{},
				})
				result.CategoriesCreated++
			}
		}

		transaction := model.Transaction{
			Date:         row.Date,
			Amount:       row.Amount.String(),
			ParsedAmount: row.Amount,
			AccountID:    accountID,
			DstAccountID: destinationAccountID,
			PayeeID:      payeeID,
			CategoryID:   categoryID,
			Paymode:      row.Paymode,
			Status:       row.Status,
			Memo:         row.Memo,
			Tags:         row.Tags,
			Number:       row.Number,
		}
		applyTransferFields(&transaction, row)
		book.Transactions = append(book.Transactions, transaction)
		result.TransactionsAdded++
	}

	// Parse Tags strings to TagIDs for programmatic access
	book.ParseAllTagStrings()
	// Calculate usage counts after tags are parsed
	book.CountUsage()

	return result, nil
}

func transactionCSVRowFingerprint(row TransactionCSVRow) string {
	return transactionFieldsFingerprint(
		row.Date,
		normalizedName(row.Account),
		normalizedName(row.Payee),
		normalizedName(row.Category),
		row.Amount.String(),
		row.Paymode,
		row.Status,
		row.Memo,
		row.Tags,
		row.Number,
		normalizedName(row.DestinationAccount),
		transactionCSVRowDestinationAmount(row),
	)
}

func transactionCSVRowDestinationAmount(row TransactionCSVRow) string {
	if row.HasDestinationAmount {
		return row.DestinationAmount.String()
	}
	return ""
}

func transactionFieldsFingerprint(date int, account string, payee string, category string, amount string, paymode int, status int, memo string, tags string, number string, destinationAccount string, destinationAmount string) string {
	return strings.Join([]string{
		strconv.Itoa(date),
		account,
		payee,
		category,
		amount,
		strconv.Itoa(paymode),
		strconv.Itoa(status),
		memo,
		tags,
		number,
		destinationAccount,
		destinationAmount,
	}, "\x1f")
}

func transactionFingerprint(transaction model.Transaction, accountNames map[int]string, payeeNames map[int]string, categoryNames map[int]string) string {
	return strings.Join([]string{
		strconv.Itoa(transaction.Date),
		normalizedName(accountNames[transaction.AccountID]),
		normalizedName(payeeNames[transaction.PayeeID]),
		normalizedName(categoryNames[transaction.CategoryID]),
		transactionAmountText(transaction),
		strconv.Itoa(transaction.Paymode),
		strconv.Itoa(transaction.Status),
		transaction.Memo,
		transaction.Tags,
		transaction.Number,
		normalizedName(accountNames[transaction.DstAccountID]),
		transactionXferAmountText(transaction),
	}, "\x1f")
}

func transactionXferAmountText(transaction model.Transaction) string {
	if transaction.XferAmount != "" {
		return transaction.XferAmount
	}
	if transaction.DstAccountID != 0 {
		return transaction.ParsedXferAmount.String()
	}
	return ""
}

func transactionAmountText(transaction model.Transaction) string {
	if transaction.Amount != "" {
		return transaction.Amount
	}
	return transaction.ParsedAmount.String()
}

func ApplyTransactionsCSVRowsExpandedSplits(book *model.Book, rows []TransactionCSVRow, defaultCurrencyID int) (ApplyTransactionsResult, error) {
	result := ApplyTransactionsResult{}
	context := newApplyContext(book, defaultCurrencyID)
	seenGroups := map[string]bool{}
	accountNames := accountNamesByID(book.Accounts)
	payeeNames := payeeNamesByID(book.Payees)
	categoryNames := categoryNamesByID(book.Categories)
	for _, transaction := range book.Transactions {
		seenGroups[expandedSplitTransactionFingerprint(transaction, accountNames, payeeNames, categoryNames)] = true
	}

	for index := 0; index < len(rows); {
		end := index + 1
		for end < len(rows) && sameExpandedSplitTransaction(rows[index], rows[end]) {
			end++
		}

		group := rows[index:end]
		fingerprint := expandedSplitGroupFingerprint(group)
		if seenGroups[fingerprint] {
			result.DuplicatesSkipped++
			index = end
			continue
		}
		seenGroups[fingerprint] = true

		transaction, groupResult, err := context.transactionFromExpandedGroup(group)
		if err != nil {
			return ApplyTransactionsResult{}, err
		}
		book.Transactions = append(book.Transactions, transaction)
		result.TransactionsAdded++
		result.AccountsCreated += groupResult.AccountsCreated
		result.PayeesCreated += groupResult.PayeesCreated
		result.CategoriesCreated += groupResult.CategoriesCreated
		index = end
	}

	return result, nil
}

func expandedSplitGroupFingerprint(group []TransactionCSVRow) string {
	rowFingerprints := make([]string, 0, len(group))
	for _, row := range group {
		rowFingerprints = append(rowFingerprints, transactionCSVRowFingerprint(row))
	}
	if group[0].TransactionID != "" {
		rowFingerprints = append([]string{group[0].TransactionID}, rowFingerprints...)
	}
	return strings.Join(rowFingerprints, "\x1e")
}

func expandedSplitTransactionFingerprint(transaction model.Transaction, accountNames map[int]string, payeeNames map[int]string, categoryNames map[int]string) string {
	accountName := accountNames[transaction.AccountID]
	payeeName := payeeNames[transaction.PayeeID]
	if len(transaction.Splits) == 0 {
		return transactionFieldsFingerprint(
			transaction.Date,
			normalizedName(accountName),
			normalizedName(payeeName),
			normalizedName(categoryNames[transaction.CategoryID]),
			transactionAmountText(transaction),
			transaction.Paymode,
			transaction.Status,
			transaction.Memo,
			transaction.Tags,
			transaction.Number,
			normalizedName(accountNames[transaction.DstAccountID]),
			transactionXferAmountText(transaction),
		)
	}

	rowFingerprints := make([]string, 0, len(transaction.Splits))
	for _, split := range transaction.Splits {
		rowFingerprints = append(rowFingerprints, transactionFieldsFingerprint(
			transaction.Date,
			normalizedName(accountName),
			normalizedName(payeeName),
			normalizedName(categoryNames[split.CategoryID]),
			splitAmountText(split),
			transaction.Paymode,
			transaction.Status,
			split.Memo,
			transaction.Tags,
			transaction.Number,
			normalizedName(accountNames[transaction.DstAccountID]),
			transactionXferAmountText(transaction),
		))
	}
	return strings.Join(rowFingerprints, "\x1e")
}

func splitAmountText(split model.Split) string {
	if split.Amount != "" {
		return split.Amount
	}
	return split.ParsedAmount.String()
}

type applyContext struct {
	book              *model.Book
	defaultCurrencyID int
	accountIDs        map[string]int
	payeeIDs          map[string]int
	categoryIDs       map[string]int
	nextAccountID     int
	nextPayeeID       int
	nextCategoryID    int
}

func newApplyContext(book *model.Book, defaultCurrencyID int) *applyContext {
	return &applyContext{
		book:              book,
		defaultCurrencyID: defaultCurrencyID,
		accountIDs:        accountIDsByName(book.Accounts),
		payeeIDs:          payeeIDsByName(book.Payees),
		categoryIDs:       categoryIDsByName(book.Categories),
		nextAccountID:     nextAccountKey(book.Accounts),
		nextPayeeID:       nextPayeeKey(book.Payees),
		nextCategoryID:    nextCategoryKey(book.Categories),
	}
}

func (context *applyContext) transactionFromExpandedGroup(group []TransactionCSVRow) (model.Transaction, ApplyTransactionsResult, error) {
	result := ApplyTransactionsResult{}
	if len(group) == 0 {
		return model.Transaction{}, result, fmt.Errorf("empty expanded CSV group")
	}

	first := group[0]
	accountID, created := context.accountID(first.Account)
	if created {
		result.AccountsCreated++
	}
	payeeID, created := context.payeeID(first.Payee)
	if created {
		result.PayeesCreated++
	}

	if len(group) == 1 {
		categoryID, created := context.categoryID(first.Category)
		if created {
			result.CategoriesCreated++
		}
		destinationAccountID, created := context.accountID(first.DestinationAccount)
		if created {
			result.AccountsCreated++
		}
		transaction := model.Transaction{
			Date:         first.Date,
			Amount:       first.Amount.String(),
			ParsedAmount: first.Amount,
			AccountID:    accountID,
			DstAccountID: destinationAccountID,
			PayeeID:      payeeID,
			CategoryID:   categoryID,
			Paymode:      first.Paymode,
			Status:       first.Status,
			Memo:         first.Memo,
			Tags:         first.Tags,
			Number:       first.Number,
		}
		applyTransferFields(&transaction, first)
		return transaction, result, nil
	}

	destinationAccountID, created := context.accountID(first.DestinationAccount)
	if created {
		result.AccountsCreated++
	}
	amount := group[0].Amount
	splits := make([]model.Split, 0, len(group))
	splitCategories := make([]string, 0, len(group))
	splitAmounts := make([]string, 0, len(group))
	splitMemos := make([]string, 0, len(group))
	for index, row := range group {
		categoryID, created := context.categoryID(row.Category)
		if created {
			result.CategoriesCreated++
		}
		if index > 0 {
			next, err := amount.Add(row.Amount)
			if err != nil {
				return model.Transaction{}, result, fmt.Errorf("expanded split group amount: %w", err)
			}
			amount = next
		}
		splits = append(splits, model.Split{
			CategoryID:   categoryID,
			Amount:       row.Amount.String(),
			ParsedAmount: row.Amount,
			Memo:         row.Memo,
		})
		splitCategories = append(splitCategories, strconv.Itoa(categoryID))
		splitAmounts = append(splitAmounts, row.Amount.String())
		splitMemos = append(splitMemos, row.Memo)
	}

	transaction := model.Transaction{
		Date:          first.Date,
		Amount:        amount.String(),
		ParsedAmount:  amount,
		AccountID:     accountID,
		DstAccountID:  destinationAccountID,
		PayeeID:       payeeID,
		CategoryID:    splits[0].CategoryID,
		Paymode:       first.Paymode,
		Status:        first.Status,
		Memo:          expandedGroupParentMemo(first),
		Tags:          first.Tags,
		Number:        first.Number,
		SplitCategory: strings.Join(splitCategories, "||"),
		SplitAmount:   strings.Join(splitAmounts, "||"),
		SplitMemo:     strings.Join(splitMemos, "||"),
		Splits:        splits,
	}
	applyTransferFields(&transaction, first)
	return transaction, result, nil
}

func expandedGroupParentMemo(first TransactionCSVRow) string {
	if strings.TrimSpace(first.ParentMemo) != "" {
		return first.ParentMemo
	}
	return first.Memo
}

func (context *applyContext) accountID(name string) (int, bool) {
	key := normalizedName(name)
	if key == "" {
		return 0, false
	}
	existingID, ok := context.accountIDs[key]
	if ok {
		return existingID, false
	}
	accountID := context.nextAccountID
	context.nextAccountID++
	context.accountIDs[key] = accountID
	context.book.Accounts = append(context.book.Accounts, model.Account{
		Key:        accountID,
		Name:       name,
		CurrencyID: context.defaultCurrencyID,
	})
	return accountID, true
}

func (context *applyContext) payeeID(name string) (int, bool) {
	key := normalizedName(name)
	if key == "" {
		return 0, false
	}
	existingID, ok := context.payeeIDs[key]
	if ok {
		return existingID, false
	}
	payeeID := context.nextPayeeID
	context.nextPayeeID++
	context.payeeIDs[key] = payeeID
	context.book.Payees = append(context.book.Payees, model.Payee{Key: payeeID, Name: name})
	return payeeID, true
}

func (context *applyContext) categoryID(name string) (int, bool) {
	key := normalizedName(name)
	if key == "" {
		return 0, false
	}
	existingID, ok := context.categoryIDs[key]
	if ok {
		return existingID, false
	}
	categoryID := context.nextCategoryID
	context.nextCategoryID++
	context.categoryIDs[key] = categoryID
	context.book.Categories = append(context.book.Categories, model.Category{
		Key:     categoryID,
		Name:    name,
		Budgets: map[int]string{},
	})
	return categoryID, true
}

func sameExpandedSplitTransaction(left TransactionCSVRow, right TransactionCSVRow) bool {
	if left.TransactionID != "" || right.TransactionID != "" {
		if left.TransactionID != right.TransactionID {
			return false
		}
	}
	return left.Date == right.Date &&
		normalizedName(left.Account) == normalizedName(right.Account) &&
		normalizedName(left.Payee) == normalizedName(right.Payee) &&
		left.Paymode == right.Paymode &&
		left.Status == right.Status &&
		left.Tags == right.Tags &&
		left.Number == right.Number &&
		normalizedName(left.DestinationAccount) == normalizedName(right.DestinationAccount) &&
		transactionCSVRowDestinationAmount(left) == transactionCSVRowDestinationAmount(right)
}

func applyTransferFields(transaction *model.Transaction, row TransactionCSVRow) {
	if row.HasDestinationAmount {
		transaction.XferAmount = row.DestinationAmount.String()
		transaction.ParsedXferAmount = row.DestinationAmount
		// OF_INTXFER (0x08) = internal transfer, OF_ADVXFER (0x10) = advanced transfer with dest amount
		transaction.Flags = 0x08 | 0x10
	}
}

func accountIDsByName(accounts []model.Account) map[string]int {
	ids := map[string]int{}
	for _, account := range accounts {
		key := normalizedName(account.Name)
		if key != "" {
			ids[key] = account.Key
		}
	}
	return ids
}

func accountNamesByID(accounts []model.Account) map[int]string {
	names := map[int]string{}
	for _, account := range accounts {
		if account.Name != "" {
			names[account.Key] = account.Name
		}
	}
	return names
}

func payeeIDsByName(payees []model.Payee) map[string]int {
	ids := map[string]int{}
	for _, payee := range payees {
		key := normalizedName(payee.Name)
		if key != "" {
			ids[key] = payee.Key
		}
	}
	return ids
}

func payeeNamesByID(payees []model.Payee) map[int]string {
	names := map[int]string{}
	for _, payee := range payees {
		if payee.Name != "" {
			names[payee.Key] = payee.Name
		}
	}
	return names
}

func categoryIDsByName(categories []model.Category) map[string]int {
	ids := map[string]int{}
	for _, category := range categories {
		key := normalizedName(category.Name)
		if key != "" {
			ids[key] = category.Key
		}
	}
	return ids
}

func normalizedName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func categoryNamesByID(categories []model.Category) map[int]string {
	names := map[int]string{}
	for _, category := range categories {
		if category.Name != "" {
			names[category.Key] = category.Name
		}
	}
	return names
}

func nextAccountKey(accounts []model.Account) int {
	next := 1
	for _, account := range accounts {
		if account.Key >= next {
			next = account.Key + 1
		}
	}
	return next
}

func nextPayeeKey(payees []model.Payee) int {
	next := 1
	for _, payee := range payees {
		if payee.Key >= next {
			next = payee.Key + 1
		}
	}
	return next
}

func nextCategoryKey(categories []model.Category) int {
	next := 1
	for _, category := range categories {
		if category.Key >= next {
			next = category.Key + 1
		}
	}
	return next
}
