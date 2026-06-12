package upgrade

import "github.com/robinxaix/gohomebank/internal/model"

// toV10 migrates transaction flags OLDF_VALID and OLDF_REMIND to the status field.
// C reference: homebank_upgrade_to_v10() in hb-xml.c:253-287
func toV10(book *model.Book, result *Result) {
	for i := range book.Transactions {
		txn := &book.Transactions[i]
		txn.Status = model.TXN_STATUS_NONE
		if txn.Flags&model.OLDF_VALID != 0 {
			txn.Status = model.TXN_STATUS_RECONCILED
		} else if txn.Flags&model.OLDF_REMIND != 0 {
			txn.Status = model.TXN_OLDSTATUS_REMIND
		}
		txn.Flags &^= model.OLDF_VALID | model.OLDF_REMIND
	}
	record(result, "v10: migrate OLDF_VALID/OLDF_REMIND to status field")
}
