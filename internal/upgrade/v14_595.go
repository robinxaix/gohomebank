package upgrade

import "github.com/robinxaix/gohomebank/internal/model"

// toV14_595 sanitizes account positions by renumbering sequentially.
// C reference: homebank_upgrade_to_v14_595() in hb-xml.c:437-443
func toV14_595(book *model.Book, result *Result) {
	book.AccountPositionSanitize()
	record(result, "v14_595: sanitize account positions")
}
