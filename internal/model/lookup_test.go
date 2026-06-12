package model

import (
	"testing"
)

func TestTagByName(t *testing.T) {
	book := &Book{
		Tags: []Tag{
			{Key: 1, Name: "Groceries"},
			{Key: 2, Name: "Monthly"},
			{Key: 3, Name: "groceries"}, // duplicate name, different case
		},
	}

	tests := []struct {
		name    string
		input   string
		wantKey int
		wantNil bool
	}{
		{"exact match", "Groceries", 1, false},
		{"case insensitive", "groceries", 1, false},
		{"case insensitive 2", "GROCERIES", 1, false},
		{"not found", "Utilities", 0, true},
		{"empty", "", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := book.TagByName(tt.input)
			if tt.wantNil {
				if got != nil {
					t.Errorf("TagByName(%q) = %v, want nil", tt.input, got)
				}
			} else {
				if got == nil {
					t.Errorf("TagByName(%q) = nil, want key %d", tt.input, tt.wantKey)
				} else if got.Key != tt.wantKey {
					t.Errorf("TagByName(%q) key = %d, want %d", tt.input, got.Key, tt.wantKey)
				}
			}
		})
	}
}

func TestTagByKey(t *testing.T) {
	book := &Book{
		Tags: []Tag{
			{Key: 1, Name: "Groceries"},
			{Key: 5, Name: "Monthly"},
			{Key: 10, Name: "Urgent"},
		},
	}

	tests := []struct {
		name    string
		input   int
		wantNil bool
	}{
		{"existing key 1", 1, false},
		{"existing key 5", 5, false},
		{"existing key 10", 10, false},
		{"non-existing key", 99, true},
		{"zero key", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := book.TagByKey(tt.input)
			if tt.wantNil && got != nil {
				t.Errorf("TagByKey(%d) = %v, want nil", tt.input, got)
			}
			if !tt.wantNil && got == nil {
				t.Errorf("TagByKey(%d) = nil, want non-nil", tt.input)
			}
		})
	}
}

func TestTagNames(t *testing.T) {
	book := &Book{
		Tags: []Tag{
			{Key: 1, Name: "Groceries"},
			{Key: 2, Name: "Monthly"},
			{Key: 3, Name: "Urgent"},
		},
	}

	tests := []struct {
		name    string
		input   []int
		wantLen int
		want    []string
	}{
		{"multiple existing", []int{1, 2}, 2, []string{"Groceries", "Monthly"}},
		{"single existing", []int{3}, 1, []string{"Urgent"}},
		{"empty", []int{}, 0, []string{}},
		{"with non-existing", []int{1, 99, 2}, 2, []string{"Groceries", "Monthly"}},
		{"all existing", []int{1, 2, 3}, 3, []string{"Groceries", "Monthly", "Urgent"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := book.TagNames(tt.input)
			if len(got) != tt.wantLen {
				t.Errorf("TagNames() len = %d, want %d", len(got), tt.wantLen)
			}
			for i, name := range got {
				if i < len(tt.want) && name != tt.want[i] {
					t.Errorf("TagNames()[%d] = %q, want %q", i, name, tt.want[i])
				}
			}
		})
	}
}

func TestTagIDsFromNames(t *testing.T) {
	book := &Book{
		Tags: []Tag{
			{Key: 5, Name: "Groceries"},
			{Key: 10, Name: "Monthly"},
			{Key: 15, Name: "Urgent"},
		},
	}

	tests := []struct {
		name    string
		input   []string
		wantLen int
		want    []int
	}{
		{"multiple existing", []string{"Groceries", "Monthly"}, 2, []int{5, 10}},
		{"single existing", []string{"Urgent"}, 1, []int{15}},
		{"empty", []string{}, 0, []int{}},
		{"case insensitive", []string{"GROCERIES", "monthly"}, 2, []int{5, 10}},
		{"with non-existing", []string{"Groceries", "Unknown", "Monthly"}, 2, []int{5, 10}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := book.TagIDsFromNames(tt.input)
			if len(got) != tt.wantLen {
				t.Errorf("TagIDsFromNames() len = %d, want %d", len(got), tt.wantLen)
			}
			for i, key := range got {
				if i < len(tt.want) && key != tt.want[i] {
					t.Errorf("TagIDsFromNames()[%d] = %d, want %d", i, key, tt.want[i])
				}
			}
		})
	}
}

func TestTagsString(t *testing.T) {
	book := &Book{
		Tags: []Tag{
			{Key: 1, Name: "Groceries"},
			{Key: 2, Name: "Monthly"},
			{Key: 3, Name: "Urgent"},
		},
	}

	tests := []struct {
		name  string
		input []int
		want  string
	}{
		{"multiple", []int{1, 2}, "Groceries Monthly"},
		{"single", []int{3}, "Urgent"},
		{"empty", []int{}, ""},
		{"with non-existing", []int{1, 99, 2}, "Groceries Monthly"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := book.TagsString(tt.input)
			if got != tt.want {
				t.Errorf("TagsString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseTagsString(t *testing.T) {
	book := &Book{
		Tags: []Tag{
			{Key: 5, Name: "Groceries"},
			{Key: 10, Name: "Monthly"},
		},
	}

	tests := []struct {
		name     string
		input    string
		wantNil  bool
		wantLen  int
		wantKeys []int
	}{
		{"valid tags", "Groceries Monthly", false, 2, []int{5, 10}},
		{"single tag", "Monthly", false, 1, []int{10}},
		{"empty string", "", true, 0, nil},
		{"nil book", "", true, 0, nil},
		{"unknown tag", "Unknown", false, 0, []int{}},
		{"mixed", "Groceries Unknown Monthly", false, 2, []int{5, 10}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := book.ParseTagsString(tt.input)
			if tt.wantNil && got != nil {
				t.Errorf("ParseTagsString(%q) = %v, want nil", tt.input, got)
				return
			}
			if !tt.wantNil && got == nil {
				t.Errorf("ParseTagsString(%q) = nil, want non-nil", tt.input)
				return
			}
			if len(got) != tt.wantLen {
				t.Errorf("ParseTagsString(%q) len = %d, want %d", tt.input, len(got), tt.wantLen)
			}
			for i, key := range got {
				if i < len(tt.wantKeys) && key != tt.wantKeys[i] {
					t.Errorf("ParseTagsString(%q)[%d] = %d, want %d", tt.input, i, key, tt.wantKeys[i])
				}
			}
		})
	}
}

func TestTagKeySet(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  map[int]bool
	}{
		{"with duplicates", []int{1, 2, 1, 3, 2}, map[int]bool{1: true, 2: true, 3: true}},
		{"no duplicates", []int{1, 2, 3}, map[int]bool{1: true, 2: true, 3: true}},
		{"empty", []int{}, map[int]bool{}},
		{"single", []int{5}, map[int]bool{5: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TagKeySet(tt.input)
			if len(got) != len(tt.want) {
				t.Errorf("TagKeySet() len = %d, want %d", len(got), len(tt.want))
			}
			for key := range tt.want {
				if !got[key] {
					t.Errorf("TagKeySet()[%d] missing", key)
				}
			}
		})
	}
}

func TestCountUsage(t *testing.T) {
	book := &Book{
		Categories: []Category{
			{Key: 1, Name: "Food"},
			{Key: 2, Name: "Groceries"},
			{Key: 3, Name: "Transport"},
		},
		Payees: []Payee{
			{Key: 1, Name: "Supermarket"},
			{Key: 2, Name: "Gas Station"},
			{Key: 3, Name: "Restaurant"},
		},
		Tags: []Tag{
			{Key: 1, Name: "weekly"},
			{Key: 2, Name: "monthly"},
			{Key: 3, Name: "urgent"},
		},
		Transactions: []Transaction{
			{CategoryID: 2, PayeeID: 1, TagIDs: []int{1, 2}}, // Groceries, Supermarket, weekly+monthly
			{CategoryID: 2, PayeeID: 1, TagIDs: []int{1}},    // Groceries, Supermarket, weekly
			{CategoryID: 3, PayeeID: 2, TagIDs: []int{3}},    // Transport, Gas Station, urgent
			{CategoryID: 1, PayeeID: 3, TagIDs: []int{}},     // Food, Restaurant, no tags
			{CategoryID: 0, PayeeID: 0, TagIDs: []int{1, 3}}, // No cat, No payee, weekly+urgent
			{CategoryID: 1, PayeeID: 1, TagIDs: []int{2}},    // Food, Supermarket, monthly
		},
		Favorites: []Favorite{
			{CategoryID: 2, PayeeID: 1, TagIDs: []int{1}}, // Groceries, Supermarket, weekly
			{CategoryID: 3, PayeeID: 2, TagIDs: []int{3}}, // Transport, Gas Station, urgent
		},
	}

	book.CountUsage()

	// Check category usage
	if book.Categories[0].NbUse != 2 { // Food: transaction 4 + transaction 6
		t.Errorf("Category Food NbUse = %d, want 2", book.Categories[0].NbUse)
	}
	if book.Categories[1].NbUse != 3 { // Groceries: transaction 1 + transaction 2 + favorite 1
		t.Errorf("Category Groceries NbUse = %d, want 3", book.Categories[1].NbUse)
	}
	if book.Categories[2].NbUse != 2 { // Transport: transaction 3 + favorite 2
		t.Errorf("Category Transport NbUse = %d, want 2", book.Categories[2].NbUse)
	}

	// Check payee usage
	if book.Payees[0].NbUse != 4 { // Supermarket: transaction 1 + transaction 2 + transaction 6 + favorite 1
		t.Errorf("Payee Supermarket NbUse = %d, want 4", book.Payees[0].NbUse)
	}
	if book.Payees[1].NbUse != 2 { // Gas Station: transaction 3 + favorite 2
		t.Errorf("Payee Gas Station NbUse = %d, want 2", book.Payees[1].NbUse)
	}
	if book.Payees[2].NbUse != 1 { // Restaurant: transaction 4
		t.Errorf("Payee Restaurant NbUse = %d, want 1", book.Payees[2].NbUse)
	}

	// Check tag usage
	if book.Tags[0].NbUse != 4 { // weekly: transaction 1 + transaction 2 + transaction 5 + favorite 1
		t.Errorf("Tag weekly NbUse = %d, want 4", book.Tags[0].NbUse)
	}
	if book.Tags[1].NbUse != 2 { // monthly: transaction 1 + transaction 6
		t.Errorf("Tag monthly NbUse = %d, want 2", book.Tags[1].NbUse)
	}
	if book.Tags[2].NbUse != 3 { // urgent: transaction 3 + transaction 5 + favorite 2
		t.Errorf("Tag urgent NbUse = %d, want 3", book.Tags[2].NbUse)
	}
}

func TestCountUsage_NilBook(t *testing.T) {
	var book *Book
	book.CountUsage() // Should not panic
}

func TestCountUsage_EmptyBook(t *testing.T) {
	book := &Book{}
	book.CountUsage() // Should not panic
}

func TestCountUsage_WithSplits(t *testing.T) {
	book := &Book{
		Categories: []Category{
			{Key: 1, Name: "Food"},
			{Key: 2, Name: "Groceries"},
			{Key: 3, Name: "Household"},
		},
		Transactions: []Transaction{
			{
				CategoryID: 1,
				Splits: []Split{
					{CategoryID: 2},
					{CategoryID: 3},
				},
			},
		},
	}

	book.CountUsage()

	// Main category + 2 split categories
	if book.Categories[0].NbUse != 1 {
		t.Errorf("Category Food NbUse = %d, want 1", book.Categories[0].NbUse)
	}
	if book.Categories[1].NbUse != 1 {
		t.Errorf("Category Groceries NbUse = %d, want 1", book.Categories[1].NbUse)
	}
	if book.Categories[2].NbUse != 1 {
		t.Errorf("Category Household NbUse = %d, want 1", book.Categories[2].NbUse)
	}
}
