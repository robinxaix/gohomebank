package app

// AccountCreateRequest represents the payload for creating a new account.
type AccountCreateRequest struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Number       string `json:"number"`
	BankName     string `json:"bankName"`
	Type         int    `json:"type"`
	CurrencyID   int    `json:"currencyID"`
	Initial      string `json:"initial"`
	Minimum      string `json:"minimum"`
	Maximum      string `json:"maximum"`
	Position     int    `json:"position"`
	GroupID      int    `json:"groupID"`
	Website      string `json:"website"`
	Notes        string `json:"notes"`
	CreditDay    int    `json:"creditDay"`
	RemindDate   int    `json:"remindDate"`
}

// TransactionCreateRequest represents the payload for creating a new transaction.
type TransactionCreateRequest struct {
	Date         int    `json:"date"`
	AccountID    int    `json:"accountID"`
	DstAccountID int    `json:"dstAccountID"`
	Paymode      int    `json:"paymode"`
	Status       int    `json:"status"`
	Flags        int    `json:"flags"`
	PayeeID      int    `json:"payeeID"`
	CategoryID   int    `json:"categoryID"`
	Memo         string `json:"memo"`
	Number       string `json:"number"`
	Tags         string `json:"tags"`
	Amount       string `json:"amount"`
}
