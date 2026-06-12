package model

// IsBalanceable returns whether a transaction should be included in balance
// calculations. Mirrors transaction_is_balanceable() in hb-transaction.c:1143-1156.
//
// A transaction is NOT balanceable if:
//   - It has OF_ISIMPORT or OF_ISPAST flags (always excluded)
//   - It has OF_REMIND flag and includeRemind is false
//   - Its status is TXN_STATUS_VOID
func (txn *Transaction) IsBalanceable(includeRemind bool) bool {
	if txn.Flags&(OF_ISIMPORT|OF_ISPAST) != 0 {
		return false
	}
	if txn.Flags&OF_REMIND != 0 && !includeRemind {
		return false
	}
	if txn.Status == TXN_STATUS_VOID {
		return false
	}
	return true
}
