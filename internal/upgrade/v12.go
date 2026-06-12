package upgrade

import "github.com/robinxaix/gohomebank/internal/model"

// toV12 assigns a base currency to the file.
// The C code shows a GTK dialog; for the Go rewrite, we pick the first
// available currency if BaseCurrencyID is unset.
// C reference: homebank_upgrade_to_v12() in hb-xml.c:318-326
func toV12(book *model.Book, result *Result) {
	if book.BaseCurrencyID == 0 {
		book.BaseCurrencyID = book.FirstCurrencyKey()
	}
	record(result, "v12: assign base currency")
}
