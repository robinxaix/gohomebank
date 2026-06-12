package model

import (
	"testing"

	"github.com/robinxaix/gohomebank/internal/money"
)

func TestIsBalanceable(t *testing.T) {
	tests := []struct {
		name          string
		flags         int
		status        int
		includeRemind bool
		want          bool
	}{
		{"normal transaction", 0, TXN_STATUS_NONE, false, true},
		{"cleared transaction", 0, TXN_STATUS_CLEARED, false, true},
		{"reconciled transaction", 0, TXN_STATUS_RECONCILED, false, true},
		{"void transaction", 0, TXN_STATUS_VOID, false, false},
		{"reminded excluded", OF_REMIND, TXN_STATUS_NONE, false, false},
		{"reminded included", OF_REMIND, TXN_STATUS_NONE, true, true},
		{"imported excluded", OF_ISIMPORT, TXN_STATUS_NONE, false, false},
		{"past-due excluded", OF_ISPAST, TXN_STATUS_NONE, false, false},
		{"imported+past excluded", OF_ISIMPORT | OF_ISPAST, TXN_STATUS_NONE, false, false},
		{"income still balanceable", OF_INCOME, TXN_STATUS_NONE, false, true},
		{"void+remind still excluded", OF_REMIND, TXN_STATUS_VOID, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txn := &Transaction{
				Flags:         tt.flags,
				Status:        tt.status,
				ParsedAmount:  money.NewMinorUnits(-1000, 2),
			}
			if got := txn.IsBalanceable(tt.includeRemind); got != tt.want {
				t.Errorf("IsBalanceable(%v) = %v, want %v", tt.includeRemind, got, tt.want)
			}
		})
	}
}
