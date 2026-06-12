package model

import (
	"fmt"
	"strings"
)

// ConsistencyReport tracks fixes applied during consistency checks.
type ConsistencyReport struct {
	Fixes []string
}

// Add records a consistency fix.
func (r *ConsistencyReport) Add(format string, args ...interface{}) {
	r.Fixes = append(r.Fixes, fmt.Sprintf(format, args...))
}

// Date range constants (Julian day numbers, matching HB_MINDATE/HB_MAXDATE).
const (
	HBMinDate = 693596  // 1900-01-01
	HBMaxDate = 2995898 // far future sentinel
)

// TransactionConsistency fixes broken FK references, invalid flags, and
// incorrect income flags on a transaction.
// Mirrors da_transaction_consistency() in hb-transaction.c:469-573.
func TransactionConsistency(txn *Transaction, book *Book, report *ConsistencyReport) {
	// 1. Clamp date to valid range
	if txn.Date < HBMinDate {
		report.Add("txn: clamped date %d to HBMinDate", txn.Date)
		txn.Date = HBMinDate
	} else if txn.Date > HBMaxDate {
		report.Add("txn: clamped date %d to HBMaxDate", txn.Date)
		txn.Date = HBMaxDate
	}

	// 2. Check account exists; if not, move to orphan account
	if book.AccountByKey(txn.AccountID) == nil {
		orphanKey := book.EnsureOrphanAccount()
		report.Add("txn: moved from missing account %d to orphan %d", txn.AccountID, orphanKey)
		txn.AccountID = orphanKey
	}

	// 3. Check category exists
	if txn.CategoryID != 0 && book.CategoryByKey(txn.CategoryID) == nil {
		report.Add("txn: cleared missing category %d", txn.CategoryID)
		txn.CategoryID = 0
	}

	// 4. Split category consistency
	if len(txn.Splits) > 0 {
		SplitsConsistency(txn.Splits, book, report)
		// If splits exist and have valid categories, clear parent category
		if txn.CategoryID > 0 {
			report.Add("txn: cleared category %d on split transaction", txn.CategoryID)
			txn.CategoryID = 0
		}
	}

	// 5. Check payee exists
	if txn.PayeeID != 0 && book.PayeeByKey(txn.PayeeID) == nil {
		report.Add("txn: cleared missing payee %d", txn.PayeeID)
		txn.PayeeID = 0
	}

	// 6. Fix split on internal xfer
	isIntXfer := txn.Flags&OF_INTXFER != 0 || txn.Paymode == OLDPAYMODE_INTXFER
	if isIntXfer && len(txn.Splits) > 0 {
		report.Add("txn: removed intxfer on split transaction")
		txn.Flags &^= OF_INTXFER
		txn.Paymode = PAYMODE_XFER
		txn.XferID = 0
		txn.DstAccountID = 0
	}

	// 7. For non-xfer, clear kxfer/dst_account
	isIntXfer = txn.Flags&OF_INTXFER != 0 || txn.Paymode == OLDPAYMODE_INTXFER
	if !isIntXfer {
		if txn.XferID != 0 || txn.DstAccountID != 0 {
			report.Add("txn: cleared xfer fields on non-xfer transaction")
			txn.XferID = 0
			txn.DstAccountID = 0
		}
	}

	// 8. Intxfer: check dst account exists
	isIntXfer = txn.Flags&OF_INTXFER != 0 || txn.Paymode == OLDPAYMODE_INTXFER
	if isIntXfer {
		if txn.DstAccountID < 0 {
			txn.DstAccountID = -txn.DstAccountID
		}
		if book.AccountByKey(txn.DstAccountID) == nil {
			orphanKey := book.EnsureOrphanAccount()
			report.Add("txn: moved intxfer from missing dst account %d to orphan %d", txn.DstAccountID, orphanKey)
			txn.DstAccountID = orphanKey
		}
	}

	// 9. Auto-set OF_INCOME based on amount sign
	txn.NormalizeIncomeFlag()
}

// FavoriteConsistency fixes broken FK references and invalid flags on a
// favorite (template/scheduled transaction).
// Mirrors da_archive_consistency() in hb-archive.c:254-315.
func FavoriteConsistency(fav *Favorite, book *Book, report *ConsistencyReport) {
	// 1. Check category exists
	if fav.CategoryID != 0 && book.CategoryByKey(fav.CategoryID) == nil {
		report.Add("fav: cleared missing category %d", fav.CategoryID)
		fav.CategoryID = 0
	}

	// 2. Split category consistency
	if len(fav.Splits) > 0 {
		SplitsConsistency(fav.Splits, book, report)
		if fav.CategoryID > 0 {
			report.Add("fav: cleared category %d on split favorite", fav.CategoryID)
			fav.CategoryID = 0
		}
	}

	// 3. Check payee exists
	if fav.PayeeID != 0 && book.PayeeByKey(fav.PayeeID) == nil {
		report.Add("fav: cleared missing payee %d", fav.PayeeID)
		fav.PayeeID = 0
	}

	// 4. Fix split on internal xfer
	isIntXfer := fav.Flags&OF_INTXFER != 0 || fav.Paymode == OLDPAYMODE_INTXFER
	if isIntXfer && len(fav.Splits) > 0 {
		report.Add("fav: removed intxfer on split favorite")
		fav.Flags &^= OF_INTXFER
		fav.Paymode = PAYMODE_XFER
		fav.DstAccountID = 0
	}

	// 5. For non-xfer, clear dst_account
	isIntXfer = fav.Flags&OF_INTXFER != 0 || fav.Paymode == OLDPAYMODE_INTXFER
	if !isIntXfer {
		if fav.DstAccountID != 0 {
			report.Add("fav: cleared dst_account on non-xfer favorite")
			fav.DstAccountID = 0
		}
	}

	// 6. Intxfer: if dst account missing, disable automation
	isIntXfer = fav.Flags&OF_INTXFER != 0 || fav.Paymode == OLDPAYMODE_INTXFER
	if isIntXfer {
		if book.AccountByKey(fav.DstAccountID) == nil {
			report.Add("fav: disabled automation for missing dst_account %d", fav.DstAccountID)
			fav.RecurrenceFlags &^= TF_RECUR
		}
	}
}

// AccountConsistency normalizes an account's name.
// Mirrors da_acc_consistency() in hb-account.c:355-361.
func AccountConsistency(acc *Account, report *ConsistencyReport) {
	acc.Name = strings.TrimSpace(acc.Name)
	if acc.Name == "" {
		acc.Name = "unnamed account"
		report.Add("acc: assigned default name to account %d", acc.Key)
	}
}

// PayeeConsistency normalizes a payee's name and converts old paymodes.
// Mirrors da_pay_consistency() in hb-payee.c:325-332.
func PayeeConsistency(pay *Payee, report *ConsistencyReport) {
	pay.Name = strings.TrimSpace(pay.Name)
	if pay.Paymode == OLDPAYMODE_INTXFER {
		report.Add("pay: converted OLDPAYMODE_INTXFER to PAYMODE_XFER for payee %d", pay.Key)
		pay.Paymode = PAYMODE_XFER
	}
}

// CategoryConsistency fixes missing parent references for subcategories and
// normalizes names.
// Mirrors da_cat_consistency() in hb-category.c:548-590.
func CategoryConsistency(cat *Category, book *Book, report *ConsistencyReport) {
	// Subcategory with missing parent: reassign to orphan parent
	if cat.ParentID != 0 && cat.Key > 0 {
		isSub := cat.Flags&(1<<0) != 0 // GF_SUB
		if isSub && book.CategoryByKey(cat.ParentID) == nil {
			report.Add("cat: subcategory %d has missing parent %d", cat.Key, cat.ParentID)
			cat.ParentID = 0
			cat.Flags &^= (1 << 0) // clear GF_SUB
		}
	}

	cat.Name = strings.TrimSpace(cat.Name)
	if cat.Name == "" {
		cat.Name = "unnamed category"
		report.Add("cat: assigned default name to category %d", cat.Key)
	}
}

// TagConsistency replaces spaces in tag names with hyphens.
// Mirrors da_tag_consistency() in hb-tag.c:612-616.
func TagConsistency(tag *Tag, report *ConsistencyReport) {
	if strings.Contains(tag.Name, " ") {
		report.Add("tag: replaced spaces in tag %d name", tag.Key)
		tag.Name = strings.ReplaceAll(tag.Name, " ", "-")
	}
}

// AssignmentConsistency converts old internal-xfer paymode values.
// Mirrors da_asg_consistency() in hb-assign.c:310-316.
func AssignmentConsistency(asg *Assignment, report *ConsistencyReport) {
	if asg.Paymode == OLDPAYMODE_INTXFER {
		report.Add("asg: converted OLDPAYMODE_INTXFER to PAYMODE_XFER for assignment %d", asg.Key)
		asg.Paymode = PAYMODE_XFER
	}
}

// SplitsConsistency checks split category references exist.
// Mirrors da_splits_consistency() in hb-split.c:278-302.
// Returns the number of splits with valid categories.
func SplitsConsistency(splits []Split, book *Book, report *ConsistencyReport) int {
	valid := 0
	for i := range splits {
		if splits[i].CategoryID != 0 && book.CategoryByKey(splits[i].CategoryID) == nil {
			report.Add("split: cleared missing category %d", splits[i].CategoryID)
			splits[i].CategoryID = 0
		}
		if splits[i].CategoryID != 0 {
			valid++
		}
	}
	return valid
}

// SanityCheck runs all consistency functions on the entire Book.
// Mirrors hbfile_sanity_check() in hb-hbfile.c:271-369.
func (b *Book) SanityCheck() *ConsistencyReport {
	report := &ConsistencyReport{}

	// 1. Transactions
	for i := range b.Transactions {
		TransactionConsistency(&b.Transactions[i], b, report)
	}

	// 2. Favorites
	for i := range b.Favorites {
		FavoriteConsistency(&b.Favorites[i], b, report)
	}

	// 3. Accounts
	for i := range b.Accounts {
		AccountConsistency(&b.Accounts[i], report)
	}

	// 4. Payees
	for i := range b.Payees {
		PayeeConsistency(&b.Payees[i], report)
	}

	// 5. Categories
	for i := range b.Categories {
		CategoryConsistency(&b.Categories[i], b, report)
	}

	// 6. Assignments
	for i := range b.Assignments {
		AssignmentConsistency(&b.Assignments[i], report)
	}

	// 7. Tags
	for i := range b.Tags {
		TagConsistency(&b.Tags[i], report)
	}

	// 8. Xfer link consistency verification
	XferLinkConsistency(b, report)

	return report
}

// XferLinkConsistency validates and repairs transfer links between transactions.
// It ensures that:
// 1. Each transfer link (kxfer) points to an existing transaction
// 2. The linked transaction has a matching kxfer back
// 3. The destination account of one side matches the source account of the other
// Mirrors hbfile_xfer_consistency() in hb-hbfile.c.
func XferLinkConsistency(book *Book, report *ConsistencyReport) {
	if len(book.Transactions) == 0 {
		return
	}

	// Build a map of transaction indices by XferID
	// Multiple transactions can have the same XferID (they form a transfer pair)
	txnIndicesByXferID := make(map[int][]int)
	for i, txn := range book.Transactions {
		if txn.XferID != 0 {
			isIntXfer := txn.Flags&OF_INTXFER != 0 || txn.Paymode == OLDPAYMODE_INTXFER
			if isIntXfer {
				txnIndicesByXferID[txn.XferID] = append(txnIndicesByXferID[txn.XferID], i)
			}
		}
	}

	for i := range book.Transactions {
		txn := &book.Transactions[i]
		if txn.XferID == 0 {
			continue
		}

		isIntXfer := txn.Flags&OF_INTXFER != 0 || txn.Paymode == OLDPAYMODE_INTXFER
		if !isIntXfer {
			continue
		}

		// Check if linked transaction exists
		partners, ok := txnIndicesByXferID[txn.XferID]
		if !ok || len(partners) < 2 {
			report.Add("txn: cleared dangling xfer link %d", txn.XferID)
			txn.XferID = 0
			continue
		}

		// Find the partner (the other transaction with the same XferID)
		var partner *Transaction
		for _, idx := range partners {
			if idx != i {
				partner = &book.Transactions[idx]
				break
			}
		}

		if partner == nil {
			report.Add("txn: cleared dangling xfer link %d", txn.XferID)
			txn.XferID = 0
			continue
		}

		// Check if partner links back to this transaction
		if partner.XferID != txn.XferID {
			report.Add("txn: partner missing reverse link, setting kxfer to %d", txn.XferID)
			partner.XferID = txn.XferID
		}

		// Check that accounts are correctly paired
		if partner.DstAccountID != txn.AccountID {
			report.Add("txn: xfer link %d has mismatched accounts: src=%d dst=%d, partner.dst=%d",
				txn.XferID, txn.AccountID, txn.DstAccountID, partner.DstAccountID)
		}
	}
}
