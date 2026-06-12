package upgrade

import (
	"github.com/robinxaix/gohomebank/internal/model"
	"sort"
	"strings"
)

// toV04 sorts archives (favorites) by name.
// C reference: homebank_upgrade_to_v04() in hb-xml.c:133-138
func toV04(book *model.Book, result *Result) {
	sort.SliceStable(book.Favorites, func(i, j int) bool {
		return strings.ToLower(book.Favorites[i].Memo) < strings.ToLower(book.Favorites[j].Memo)
	})
	record(result, "v04: sort archives by name")
}

// toV06 clears stale kxferacc on non-transfer transactions and archives.
// C reference: homebank_upgrade_to_v06() in hb-xml.c:163-195
// Actual consistency fixing is handled by SanityCheck, so this just marks it.
func toV06(book *model.Book, result *Result) {
	// The C code calls da_transaction_consistency and da_archive_consistency.
	// Since our SanityCheck handles this, just record the upgrade.
	record(result, "v06: consistency fix for stale kxferacc")
}

// toLowerV06 creates strong kxfer links between paired transfers.
// C reference: homebank_upgrade_lower_v06() in hb-xml.c:578-640
func toLowerV06(book *model.Book, result *Result) {
	maxKey := 0
	for _, txn := range book.Transactions {
		if txn.XferID > maxKey {
			maxKey = txn.XferID
		}
	}

	for i := range book.Transactions {
		txn := &book.Transactions[i]
		// Only process old-style internal transfers without strong links
		if txn.Paymode != model.OLDPAYMODE_INTXFER || txn.XferID != 0 {
			continue
		}
		// Search for matching child transfer
		child := findMatchingTransfer(book, txn)
		if child == nil {
			continue
		}
		// Create strong link
		maxKey++
		newKey := maxKey
		txn.Flags |= model.OF_INTXFER
		txn.XferID = newKey
		child.Flags |= model.OF_INTXFER
		child.XferID = newKey

		// Cross-reference accounts
		txn.DstAccountID = child.AccountID
		child.DstAccountID = txn.AccountID

		// If same currency, child amount = -source amount
		// If different currency, set xferamount and OF_ADVXFER
		srcAcc := book.AccountByKey(txn.AccountID)
		dstAcc := book.AccountByKey(child.AccountID)
		if srcAcc != nil && dstAcc != nil && srcAcc.CurrencyID == dstAcc.CurrencyID {
			child.ParsedAmount = txn.ParsedAmount.Negate()
		} else {
			txn.Flags |= model.OF_ADVXFER
			child.Flags |= model.OF_ADVXFER
		}
	}

	// Also fix assignment FK references
	for i := range book.Assignments {
		asg := &book.Assignments[i]
		if asg.CategoryID != 0 && book.CategoryByKey(asg.CategoryID) == nil {
			asg.CategoryID = 0
		}
		if asg.PayeeID != 0 && book.PayeeByKey(asg.PayeeID) == nil {
			asg.PayeeID = 0
		}
	}

	record(result, "lower_v06: create strong kxfer links")
}

// findMatchingTransfer searches for a matching child transfer for an old-style
// internal transfer. C reference: transaction_old_get_child_transfer() in
// hb-transaction.c.
func findMatchingTransfer(book *model.Book, source *model.Transaction) *model.Transaction {
	for i := range book.Transactions {
		candidate := &book.Transactions[i]
		if candidate == source {
			continue
		}
		// Must be an internal transfer
		if candidate.Paymode != model.OLDPAYMODE_INTXFER {
			continue
		}
		// Must have matching date
		if candidate.Date != source.Date {
			continue
		}
		// Account FK swap: source.kacc == candidate.kxferacc && source.kxferacc == candidate.kacc
		if candidate.AccountID == source.DstAccountID && candidate.DstAccountID == source.AccountID {
			// Same absolute amount
			if source.ParsedAmount.MinorUnits() == -candidate.ParsedAmount.MinorUnits() {
				return candidate
			}
		}
	}
	return nil
}
