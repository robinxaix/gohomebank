package app

import (
	"path/filepath"
	"testing"
)

func TestGetAccounts(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 测试 GetAccounts
	accounts, err := GetAccounts()
	if err != nil {
		t.Fatalf("GetAccounts failed: %v", err)
	}

	// 验证返回的数据
	if accounts == nil {
		t.Fatal("GetAccounts returned nil")
	}

	// 验证账户数量与 Book 一致
	if len(accounts) != len(currentBook.Accounts) {
		t.Errorf("Account count mismatch: %d vs %d", len(accounts), len(currentBook.Accounts))
	}

	// 验证第一个账户有必要的字段
	if len(accounts) > 0 {
		acc := accounts[0]
		if acc["id"] == nil {
			t.Error("Account missing id field")
		}
		if acc["name"] == nil {
			t.Error("Account missing name field")
		}
		if acc["type"] == nil {
			t.Error("Account missing type field")
		}
	}
}

func TestGetAccountsNoBook(t *testing.T) {
	// 确保没有 Book 加载
	currentBook = nil

	_, err := GetAccounts()
	if err == nil {
		t.Error("GetAccounts should return error when no book is loaded")
	}
}

func TestGetAccountByID(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 获取一个已存在的账户
	accounts, err := GetAccounts()
	if err != nil {
		t.Fatalf("GetAccounts failed: %v", err)
	}
	if len(accounts) == 0 {
		t.Skip("No accounts in test file")
	}

	// 获取 accountID
	var accountID int
	switch v := accounts[0]["id"].(type) {
	case int:
		accountID = v
	case float64:
		accountID = int(v)
	default:
		t.Fatalf("Unexpected id type: %T", accounts[0]["id"])
	}

	// 测试获取账户
	account, err := GetAccountByID(accountID)
	if err != nil {
		t.Fatalf("GetAccountByID failed: %v", err)
	}

	// 验证返回的数据
	if account["id"] != accountID {
		t.Errorf("Account id mismatch: %v vs %d", account["id"], accountID)
	}
}

func TestGetAccountByIDNotFound(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 测试不存在的账户
	_, err = GetAccountByID(999999)
	if err == nil {
		t.Error("GetAccountByID should return error for non-existent account")
	}
}

func TestAddAccount(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 获取初始账户数量
	initialCount := len(currentBook.Accounts)

	// 测试添加账户
	newAccount := map[string]interface{}{
		"id":       100,
		"name":     "Test Account",
		"type":     1,
		"currency": 0,
	}
	err = AddAccount(newAccount)
	if err != nil {
		t.Fatalf("AddAccount failed: %v", err)
	}

	// 验证账户数量增加
	if len(currentBook.Accounts) != initialCount+1 {
		t.Errorf("Account count = %d, want %d", len(currentBook.Accounts), initialCount+1)
	}

	// 验证新账户存在
	account, err := GetAccountByID(100)
	if err != nil {
		t.Errorf("GetAccountByID failed for new account: %v", err)
	}
	if account["name"] != "Test Account" {
		t.Errorf("Account name = %v, want Test Account", account["name"])
	}
}

func TestUpdateAccount(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 获取一个已存在的账户
	accounts, err := GetAccounts()
	if err != nil {
		t.Fatalf("GetAccounts failed: %v", err)
	}
	if len(accounts) == 0 {
		t.Skip("No accounts in test file")
	}

	// 获取 accountID
	var accountID int
	switch v := accounts[0]["id"].(type) {
	case int:
		accountID = v
	case float64:
		accountID = int(v)
	default:
		t.Fatalf("Unexpected id type: %T", accounts[0]["id"])
	}

	// 测试更新账户
	updatedName := "Updated Account Name"
	err = UpdateAccount(accountID, map[string]interface{}{
		"name": updatedName,
	})
	if err != nil {
		t.Fatalf("UpdateAccount failed: %v", err)
	}

	// 验证更新成功
	account, err := GetAccountByID(accountID)
	if err != nil {
		t.Fatalf("GetAccountByID failed: %v", err)
	}
	if account["name"] != updatedName {
		t.Errorf("Account name = %v, want %v", account["name"], updatedName)
	}
}

func TestDeleteAccount(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 先添加一个账户
	newAccount := map[string]interface{}{
		"id":   200,
		"name": "Account To Delete",
		"type": 1,
	}
	err = AddAccount(newAccount)
	if err != nil {
		t.Fatalf("AddAccount failed: %v", err)
	}

	// 获取初始账户数量
	initialCount := len(currentBook.Accounts)

	// 测试删除账户
	err = DeleteAccount(200)
	if err != nil {
		t.Fatalf("DeleteAccount failed: %v", err)
	}

	// 验证账户数量减少
	if len(currentBook.Accounts) != initialCount-1 {
		t.Errorf("Account count = %d, want %d", len(currentBook.Accounts), initialCount-1)
	}

	// 验证账户已被删除
	_, err = GetAccountByID(200)
	if err == nil {
		t.Error("Account should be deleted")
	}
}

func TestGetAccountBalances(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 测试 GetAccountBalances
	balances, err := GetAccountBalances()
	if err != nil {
		t.Fatalf("GetAccountBalances failed: %v", err)
	}

	// 验证返回的数据
	if balances == nil {
		t.Fatal("GetAccountBalances returned nil")
	}

	// 验证账户数量匹配
	if len(balances) != len(currentBook.Accounts) {
		t.Errorf("Balance count mismatch: %d vs %d", len(balances), len(currentBook.Accounts))
	}
}

func TestGetAccountBalancesByType(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 获取一个已存在的账户
	accounts, err := GetAccounts()
	if err != nil {
		t.Fatalf("GetAccounts failed: %v", err)
	}
	if len(accounts) == 0 {
		t.Skip("No accounts in test file")
	}

	// 获取 accountID
	var accountID int
	switch v := accounts[0]["id"].(type) {
	case int:
		accountID = v
	case float64:
		accountID = int(v)
	default:
		t.Fatalf("Unexpected id type: %T", accounts[0]["id"])
	}

	// 测试 GetAccountBalancesByType
	balances, err := GetAccountBalancesByType(accountID)
	if err != nil {
		t.Fatalf("GetAccountBalancesByType failed: %v", err)
	}

	// 验证返回的数据
	if balances["reconciled"] == nil {
		t.Error("Missing reconciled balance")
	}
	if balances["cleared"] == nil {
		t.Error("Missing cleared balance")
	}
	if balances["today"] == nil {
		t.Error("Missing today balance")
	}
	if balances["future"] == nil {
		t.Error("Missing future balance")
	}
}

func TestGetGroups(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 测试 GetGroups
	groups, err := GetGroups()
	if err != nil {
		t.Fatalf("GetGroups failed: %v", err)
	}

	// 验证返回的数据
	if groups == nil {
		t.Fatal("GetGroups returned nil")
	}

	// 验证组数量与 Book 一致
	if len(groups) != len(currentBook.Groups) {
		t.Errorf("Group count mismatch: %d vs %d", len(groups), len(currentBook.Groups))
	}
}

func TestAddGroup(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 获取初始组数量
	initialCount := len(currentBook.Groups)

	// 测试添加组
	newGroup := map[string]interface{}{
		"id":   100,
		"name": "Test Group",
	}
	err = AddGroup(newGroup)
	if err != nil {
		t.Fatalf("AddGroup failed: %v", err)
	}

	// 验证组数量增加
	if len(currentBook.Groups) != initialCount+1 {
		t.Errorf("Group count = %d, want %d", len(currentBook.Groups), initialCount+1)
	}
}

func TestGetCurrencies(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 测试 GetCurrencies
	currencies, err := GetCurrencies()
	if err != nil {
		t.Fatalf("GetCurrencies failed: %v", err)
	}

	// 验证返回的数据
	if currencies == nil {
		t.Fatal("GetCurrencies returned nil")
	}

	// 验证货币数量与 Book 一致
	if len(currencies) != len(currentBook.Currencies) {
		t.Errorf("Currency count mismatch: %d vs %d", len(currencies), len(currentBook.Currencies))
	}
}

func TestGetBaseCurrency(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}
	defer CloseBook()

	// 检查 Book 是否有货币
	if len(currentBook.Currencies) == 0 {
		t.Skip("No currencies in test file")
	}

	// 测试 GetBaseCurrency
	currency, err := GetBaseCurrency()
	if err != nil {
		// 如果失败，打印调试信息
		t.Logf("BaseCurrencyID: %d", currentBook.BaseCurrencyID)
		t.Logf("Available currencies:")
		for _, c := range currentBook.Currencies {
			t.Logf("  - Key: %d, ISOCode: %s", c.Key, c.ISOCode)
		}
		t.Fatalf("GetBaseCurrency failed: %v", err)
	}

	// 验证返回的数据
	if currency["isoCode"] == nil {
		t.Error("Missing isoCode in base currency")
	}
	if currency["symbol"] == nil {
		t.Error("Missing symbol in base currency")
	}
}
