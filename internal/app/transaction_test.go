package app

import (
	"path/filepath"
	"testing"
)

func TestGetTransactions(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 测试 GetTransactions
	transactions, err := GetTransactions(nil)
	if err != nil {
		t.Fatalf("GetTransactions failed: %v", err)
	}

	// 验证返回的数据
	if transactions == nil {
		t.Fatal("GetTransactions returned nil")
	}

	// 验证交易数量与 Book 一致
	if len(transactions) != len(currentBook.Transactions) {
		t.Errorf("Transaction count mismatch: %d vs %d", len(transactions), len(currentBook.Transactions))
	}
}

func TestGetTransactionsNoBook(t *testing.T) {
	// 确保没有 Book 加载
	currentBook = nil

	_, err := GetTransactions(nil)
	if err == nil {
		t.Error("GetTransactions should return error when no book is loaded")
	}
}

func TestGetTransactionByIndex(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 测试获取第一个交易
	if len(currentBook.Transactions) == 0 {
		t.Skip("No transactions in test file")
	}

	transaction, err := GetTransactionByIndex(0)
	if err != nil {
		t.Fatalf("GetTransactionByIndex failed: %v", err)
	}

	// 验证返回的数据
	if transaction["date"] == nil {
		t.Error("Missing date in transaction")
	}
	if transaction["amount"] == nil {
		t.Error("Missing amount in transaction")
	}
}

func TestGetTransactionByIndexInvalid(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 测试无效的索引
	_, err = GetTransactionByIndex(99999)
	if err == nil {
		t.Error("GetTransactionByIndex should return error for invalid index")
	}
}

func TestGetTransactionsByAccount(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 获取一个账户
	if len(currentBook.Accounts) == 0 {
		t.Skip("No accounts in test file")
	}

	accountID := currentBook.Accounts[0].Key

	// 测试 GetTransactionsByAccount
	transactions, err := GetTransactionsByAccount(accountID)
	if err != nil {
		t.Fatalf("GetTransactionsByAccount failed: %v", err)
	}

	// 验证返回的数据
	if transactions == nil {
		t.Fatal("GetTransactionsByAccount returned nil")
	}

	// 验证所有交易都属于指定账户
	for _, txn := range transactions {
		var txnAccountID int
		switch v := txn["accountID"].(type) {
		case int:
			txnAccountID = v
		case float64:
			txnAccountID = int(v)
		default:
			t.Fatalf("Unexpected accountID type: %T", txn["accountID"])
		}

		var txnDstAccountID int
		switch v := txn["dstAccountID"].(type) {
		case int:
			txnDstAccountID = v
		case float64:
			txnDstAccountID = int(v)
		default:
			t.Fatalf("Unexpected dstAccountID type: %T", txn["dstAccountID"])
		}

		if txnAccountID != accountID && txnDstAccountID != accountID {
			t.Errorf("Transaction belongs to wrong account: %d or %d, want %d", txnAccountID, txnDstAccountID, accountID)
		}
	}
}

func TestAddTransaction(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 获取初始交易数量
	initialCount := len(currentBook.Transactions)

	// 测试添加交易
	if len(currentBook.Accounts) == 0 {
		t.Skip("No accounts in test file")
	}

	newTransaction := map[string]interface{}{
		"date":       20000,
		"accountID":  currentBook.Accounts[0].Key,
		"amount":     "100.00",
		"paymode":    0,
		"status":     0,
		"payeeID":    0,
		"categoryID": 0,
		"memo":       "Test Transaction",
	}
	_, err = AddTransaction(newTransaction)
	if err != nil {
		t.Fatalf("AddTransaction failed: %v", err)
	}

	// 验证交易数量增加
	if len(currentBook.Transactions) != initialCount+1 {
		t.Errorf("Transaction count = %d, want %d", len(currentBook.Transactions), initialCount+1)
	}

	// 验证 isDirty 标志
	if !isDirtyFlag {
		t.Error("isDirtyFlag should be true after AddTransaction")
	}
}

func TestUpdateTransaction(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 测试更新交易
	if len(currentBook.Transactions) == 0 {
		t.Skip("No transactions in test file")
	}

	updatedMemo := "Updated Transaction Memo"
	err = UpdateTransaction(0, map[string]interface{}{
		"memo": updatedMemo,
	})
	if err != nil {
		t.Fatalf("UpdateTransaction failed: %v", err)
	}

	// 验证更新成功
	transaction, err := GetTransactionByIndex(0)
	if err != nil {
		t.Fatalf("GetTransactionByIndex failed: %v", err)
	}
	if transaction["memo"] != updatedMemo {
		t.Errorf("Transaction memo = %v, want %v", transaction["memo"], updatedMemo)
	}
}

func TestDeleteTransaction(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 测试删除交易
	if len(currentBook.Transactions) == 0 {
		t.Skip("No transactions in test file")
	}

	initialCount := len(currentBook.Transactions)
	err = DeleteTransaction(0)
	if err != nil {
		t.Fatalf("DeleteTransaction failed: %v", err)
	}

	// 验证交易数量减少
	if len(currentBook.Transactions) != initialCount-1 {
		t.Errorf("Transaction count = %d, want %d", len(currentBook.Transactions), initialCount-1)
	}

	// 验证 isDirty 标志
	if !isDirtyFlag {
		t.Error("isDirtyFlag should be true after DeleteTransaction")
	}
}

func TestToggleTransactionStatus(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 测试切换交易状态
	if len(currentBook.Transactions) == 0 {
		t.Skip("No transactions in test file")
	}

	// 获取初始状态
	initialStatus := currentBook.Transactions[0].Status

	err = ToggleTransactionStatus(0)
	if err != nil {
		t.Fatalf("ToggleTransactionStatus failed: %v", err)
	}

	// 验证状态已切换
	newStatus := currentBook.Transactions[0].Status
	if newStatus == initialStatus {
		t.Error("Transaction status should have changed")
	}
}
