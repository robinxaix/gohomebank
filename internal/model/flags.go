package model

// Account flags (from hb-account.h).
const (
	AF_OLDBUDGET  = 1 << 0 // 0x01 pre-v0.7 budget include flag (inverted)
	AF_CLOSED     = 1 << 1 // 0x02
	AF_NOSUMMARY  = 1 << 4 // 0x10 exclude from summary
	AF_NOBUDGET   = 1 << 5 // 0x20 exclude from budget
	AF_NOREPORT   = 1 << 6 // 0x40 exclude from reports
	AF_OUTFLOWSUM = 1 << 7 // 0x80
)

// Transaction and Favorite flags (from hb-transaction.h).
const (
	OLDF_VALID   = 1 << 0  // 0x001 pre-v0.9 validated flag
	OF_INCOME    = 1 << 1  // 0x002 income (amount > 0)
	OLDF_AUTO    = 1 << 2  // 0x004 scheduled (pre-v14_59 on favorites)
	OF_INTXFER   = 1 << 3  // 0x008 internal transfer
	OF_ADVXFER   = 1 << 4  // 0x010 advanced transfer (different currencies)
	OLDF_REMIND  = 1 << 5  // 0x020 pre-v0.9 remind flag (same bit as OF_REMIND)
	OF_REMIND    = 1 << 5  // 0x020 remind flag (post-v14_59)
	OF_CHEQ2     = 1 << 6  // 0x040
	OLDF_LIMIT   = 1 << 7  // 0x080 schedule limit (pre-v14_59 on favorites)
	OF_SPLIT     = 1 << 8  // 0x100 has split transactions
	OF_ISIMPORT  = 1 << 9  // 0x200 imported transaction (excluded from balance)
	OF_ISPAST    = 1 << 10 // 0x400 past-due scheduled transaction (excluded from balance)

	// OLDF_ADDED and OLDF_CHANGED share bit positions with OF_ISIMPORT and
	// OF_ISPAST. They were edit-tracking flags used before v14_59 and are
	// cleaned up during the v14_59 upgrade. After that upgrade, bits 9 and 10
	// are repurposed for ISIMPORT/ISPAST.
	OLDF_ADDED   = 1 << 9  // 0x200 edit tracking (cleaned in v14_59)
	OLDF_CHANGED = 1 << 10 // 0x400 edit tracking (cleaned in v14_59)
)

// Transaction status values (from hb-transaction.h).
const (
	TXN_STATUS_NONE       = 0 // None
	TXN_STATUS_CLEARED    = 1 // Cleared
	TXN_STATUS_RECONCILED = 2 // Reconciled
	TXN_STATUS_VOID       = 3 // Void (was 4 before v14_59)
	TXN_OLDSTATUS_REMIND  = 3 // Old remind value (pre-v14_59, moved to OF_REMIND flag)
	TXN_OLDSTATUS_VOID    = 4 // Old void value (pre-v14_59, renumbered to 3)
)

// Favorite recurrence flags (from hb-archive.h).
const (
	TF_RECUR    = 1 << 0 // 0x01 recurring
	TF_LIMIT    = 1 << 1 // 0x02 has limit
	TF_RELATIVE = 1 << 2 // 0x04 relative recurrence
)

// Payment mode values (from enums.h).
const (
	PAYMODE_NONE       = 0
	PAYMODE_CCARD      = 1
	PAYMODE_CHECK      = 2
	PAYMODE_CASH       = 3
	PAYMODE_XFER       = 4 // external bank transfer
	OLDPAYMODE_INTXFER = 5 // pre-v1.4 internal transfer (now a flag)
)

// Auto schedule post modes (from hb-archive.h).
const (
	ARC_POSTMODE_DUEDATE = 0
	ARC_POSTMODE_PAYOUT  = 1
	ARC_POSTMODE_ADVANCE = 2
)
