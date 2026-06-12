package model

import (
	"sort"
	"strings"
)

// TagByName finds a tag by its name (case-insensitive).
// Returns nil if not found.
func (b *Book) TagByName(name string) *Tag {
	for i := range b.Tags {
		if strings.EqualFold(b.Tags[i].Name, name) {
			return &b.Tags[i]
		}
	}
	return nil
}

// TagNames returns a slice of tag names for the given tag IDs.
// Only returns names for tags that exist in the book.
func (b *Book) TagNames(tagIDs []int) []string {
	names := make([]string, 0, len(tagIDs))
	for _, id := range tagIDs {
		if tag := b.TagByKey(id); tag != nil {
			names = append(names, tag.Name)
		}
	}
	return names
}

// TagIDsFromNames returns tag keys for the given tag names.
// Only returns keys for tags that exist in the book.
func (b *Book) TagIDsFromNames(names []string) []int {
	keys := make([]int, 0, len(names))
	for _, name := range names {
		if tag := b.TagByName(name); tag != nil {
			keys = append(keys, tag.Key)
		}
	}
	return keys
}

// TagsString returns a space-separated string of tag names for the given tag IDs.
func (b *Book) TagsString(tagIDs []int) string {
	names := b.TagNames(tagIDs)
	return strings.Join(names, " ")
}

// ParseTagsString parses a space-separated string of tag names into tag IDs.
// Returns empty slice if no tags or book is nil.
func (b *Book) ParseTagsString(tagString string) []int {
	if tagString == "" {
		return nil
	}
	names := strings.Fields(tagString)
	return b.TagIDsFromNames(names)
}

// TagKeySet returns the set of tag keys used in the given slice.
// Useful for deduplication and lookup operations.
func TagKeySet(tagIDs []int) map[int]bool {
	set := make(map[int]bool)
	for _, id := range tagIDs {
		set[id] = true
	}
	return set
}

// ParseAllTagStrings converts Tags string fields to TagIDs for all entities in the book.
// This should be called after loading or importing transactions that have Tags strings
// but no TagIDs populated.
func (b *Book) ParseAllTagStrings() {
	if b == nil {
		return
	}

	// Convert transaction tags
	for i := range b.Transactions {
		if b.Transactions[i].Tags != "" && len(b.Transactions[i].TagIDs) == 0 {
			b.Transactions[i].TagIDs = b.ParseTagsString(b.Transactions[i].Tags)
		}
	}

	// Convert favorite tags
	for i := range b.Favorites {
		if b.Favorites[i].Tags != "" && len(b.Favorites[i].TagIDs) == 0 {
			b.Favorites[i].TagIDs = b.ParseTagsString(b.Favorites[i].Tags)
		}
	}

	// Convert assignment tags
	for i := range b.Assignments {
		if b.Assignments[i].Tags != "" && len(b.Assignments[i].TagIDs) == 0 {
			b.Assignments[i].TagIDs = b.ParseTagsString(b.Assignments[i].Tags)
		}
	}
}

// AccountByKey returns a pointer to the account with the given key, or nil.
func (b *Book) AccountByKey(key int) *Account {
	for i := range b.Accounts {
		if b.Accounts[i].Key == key {
			return &b.Accounts[i]
		}
	}
	return nil
}

// PayeeByKey returns a pointer to the payee with the given key, or nil.
func (b *Book) PayeeByKey(key int) *Payee {
	for i := range b.Payees {
		if b.Payees[i].Key == key {
			return &b.Payees[i]
		}
	}
	return nil
}

// CategoryByKey returns a pointer to the category with the given key, or nil.
func (b *Book) CategoryByKey(key int) *Category {
	for i := range b.Categories {
		if b.Categories[i].Key == key {
			return &b.Categories[i]
		}
	}
	return nil
}

// CurrencyByKey returns a pointer to the currency with the given key, or nil.
func (b *Book) CurrencyByKey(key int) *Currency {
	for i := range b.Currencies {
		if b.Currencies[i].Key == key {
			return &b.Currencies[i]
		}
	}
	return nil
}

// TagByKey returns a pointer to the tag with the given key, or nil.
func (b *Book) TagByKey(key int) *Tag {
	for i := range b.Tags {
		if b.Tags[i].Key == key {
			return &b.Tags[i]
		}
	}
	return nil
}

// MaxAccountKey returns the maximum account key, or 0 if there are no accounts.
func (b *Book) MaxAccountKey() int {
	max := 0
	for _, acc := range b.Accounts {
		if acc.Key > max {
			max = acc.Key
		}
	}
	return max
}

// MaxFavoriteKey returns the maximum favorite key, or 0 if there are no favorites.
func (b *Book) MaxFavoriteKey() int {
	max := 0
	for _, fav := range b.Favorites {
		if fav.Key > max {
			max = fav.Key
		}
	}
	return max
}

// AccountPositionSanitize sorts accounts by their current Position and
// reassigns sequential positions starting from 1.
// Mirrors da_acc_pos_sanitize() in hb-account.c.
func (b *Book) AccountPositionSanitize() {
	sort.SliceStable(b.Accounts, func(i, j int) bool {
		return b.Accounts[i].Position < b.Accounts[j].Position
	})
	for i := range b.Accounts {
		b.Accounts[i].Position = i + 1
	}
}

// EnsureOrphanAccount ensures an orphan account exists for misplaced transactions.
// Returns the key of the orphan account.
// Mirrors the "orphaned transactions" account creation in da_transaction_goto_orphan().
func (b *Book) EnsureOrphanAccount() int {
	const orphanName = "orphaned transactions"
	for i := range b.Accounts {
		if b.Accounts[i].Name == orphanName {
			return b.Accounts[i].Key
		}
	}
	key := b.MaxAccountKey() + 1
	b.Accounts = append(b.Accounts, Account{
		Key:      key,
		Flags:    0,
		Position: len(b.Accounts) + 1,
		Type:     1, // checking
		Name:     orphanName,
	})
	return key
}

// FirstCurrencyKey returns the key of the first currency, or 0 if none exist.
func (b *Book) FirstCurrencyKey() int {
	if len(b.Currencies) == 0 {
		return 0
	}
	return b.Currencies[0].Key
}

// CountUsage recalculates the usage counts (NbUse) for all categories, payees, and tags
// by scanning all transactions. This mirrors the C function count_usage() in hb-datamodel.c.
func (b *Book) CountUsage() {
	if b == nil {
		return
	}

	// Reset all usage counts
	for i := range b.Categories {
		b.Categories[i].NbUse = 0
	}
	for i := range b.Payees {
		b.Payees[i].NbUse = 0
	}
	for i := range b.Tags {
		b.Tags[i].NbUse = 0
	}

	// Count usage from transactions
	for _, txn := range b.Transactions {
		// Count category usage
		if txn.CategoryID != 0 {
			if cat := b.CategoryByKey(txn.CategoryID); cat != nil {
				cat.NbUse++
			}
		}

		// Count payee usage
		if txn.PayeeID != 0 {
			if payee := b.PayeeByKey(txn.PayeeID); payee != nil {
				payee.NbUse++
			}
		}

		// Count tag usage
		for _, tagID := range txn.TagIDs {
			if tag := b.TagByKey(tagID); tag != nil {
				tag.NbUse++
			}
		}

		// Count category usage from splits
		for _, split := range txn.Splits {
			if split.CategoryID != 0 {
				if cat := b.CategoryByKey(split.CategoryID); cat != nil {
					cat.NbUse++
				}
			}
		}
	}

	// Count usage from favorites
	for _, fav := range b.Favorites {
		// Count category usage
		if fav.CategoryID != 0 {
			if cat := b.CategoryByKey(fav.CategoryID); cat != nil {
				cat.NbUse++
			}
		}

		// Count payee usage
		if fav.PayeeID != 0 {
			if payee := b.PayeeByKey(fav.PayeeID); payee != nil {
				payee.NbUse++
			}
		}

		// Count tag usage
		for _, tagID := range fav.TagIDs {
			if tag := b.TagByKey(tagID); tag != nil {
				tag.NbUse++
			}
		}
	}
}
