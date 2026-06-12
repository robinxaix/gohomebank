package upgrade

import "github.com/robinxaix/gohomebank/internal/model"

// toV12_7 sets exclusion flags on closed accounts.
// C reference: homebank_upgrade_to_v12_7() in hb-xml.c:329-355
func toV12_7(book *model.Book, result *Result) {
	for i := range book.Accounts {
		acc := &book.Accounts[i]
		if acc.Flags&model.AF_CLOSED != 0 {
			if acc.Flags&model.AF_NOSUMMARY == 0 {
				acc.Flags |= model.AF_NOSUMMARY
			}
			if acc.Flags&model.AF_NOBUDGET == 0 {
				acc.Flags |= model.AF_NOBUDGET
			}
			if acc.Flags&model.AF_NOREPORT == 0 {
				acc.Flags |= model.AF_NOREPORT
			}
		}
	}
	record(result, "v12_7: set exclusion flags on closed accounts")
}
