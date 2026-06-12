package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/robinxaix/gohomebank/internal/xhb"
)

func TestLoadBook(t *testing.T) {
	// 加载测试文件
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Skip("Test file not found, skipping test")
	}

	result, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}

	// 验证返回的数据结构
	if result == nil {
		t.Fatal("LoadBook returned nil")
	}

	// 验证字段存在
	if result["title"] == nil {
		t.Error("Missing title in result")
	}
	if result["accounts"] == nil {
		t.Error("Missing accounts in result")
	}
	if result["transactions"] == nil {
		t.Error("Missing transactions in result")
	}

	// 验证 Book 已加载
	if currentBook == nil {
		t.Fatal("currentBook is nil after LoadBook")
	}

	// 验证文件路径已设置
	if currentFilePath == "" {
		t.Error("currentFilePath is empty after LoadBook")
	}

	// 验证 isDirty 标志
	if isDirtyFlag != false {
		t.Error("isDirtyFlag should be false after LoadBook")
	}
}

func TestLoadBookFromContent(t *testing.T) {
	// 读取测试文件内容
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Skip("Test file not found, skipping test")
	}

	content, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}

	// 使用文件名
	filename := "test-book.xhb"

	result, err := LoadBookFromContent(string(content), filename)
	if err != nil {
		t.Fatalf("LoadBookFromContent failed: %v", err)
	}

	// 验证返回的数据结构
	if result == nil {
		t.Fatal("LoadBookFromContent returned nil")
	}

	// 验证字段存在
	if result["title"] == nil {
		t.Error("Missing title in result")
	}

	// 验证 Book 已加载
	if currentBook == nil {
		t.Fatal("currentBook is nil after LoadBookFromContent")
	}

	// 验证文件名已设置
	if currentFilePath != filename {
		t.Errorf("currentFilePath = %v, want %v", currentFilePath, filename)
	}
}

func TestNewBook(t *testing.T) {
	// 先确保没有 Book 加载
	currentBook = nil

	result, err := NewBook()
	if err != nil {
		t.Fatalf("NewBook failed: %v", err)
	}

	// 验证返回的数据结构
	if result == nil {
		t.Fatal("NewBook returned nil")
	}

	// 验证 Book 已创建
	if currentBook == nil {
		t.Fatal("currentBook is nil after NewBook")
	}

	// 验证初始数据
	if result["accounts"] != 0 {
		t.Errorf("accounts = %v, want 0", result["accounts"])
	}
	if result["transactions"] != 0 {
		t.Errorf("transactions = %v, want 0", result["transactions"])
	}
	if result["categories"] != 0 {
		t.Errorf("categories = %v, want 0", result["categories"])
	}

	// 验证 isDirty 标志 - 新书不是脏的（与 HomeBank 一致）
	if isDirtyFlag != false {
		t.Error("isDirtyFlag should be false after NewBook (new book is not dirty)")
	}
}

func TestSaveBookToString(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Skip("Test file not found, skipping test")
	}

	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}

	// 测试 SaveBookToString
	content, err := SaveBookToString()
	if err != nil {
		t.Fatalf("SaveBookToString failed: %v", err)
	}

	// 验证返回的内容是有效的 XML
	if content == "" {
		t.Error("SaveBookToString returned empty string")
	}

	// 验证可以重新解析
	book, _, err := xhb.LoadString(content)
	if err != nil {
		t.Fatalf("Failed to reload book from saved content: %v", err)
	}

	// 验证数据一致性
	if len(book.Accounts) != len(currentBook.Accounts) {
		t.Errorf("Account count mismatch: %d vs %d", len(book.Accounts), len(currentBook.Accounts))
	}
}

func TestHasBookLoaded(t *testing.T) {
	// 测试无 Book 加载的情况
	currentBook = nil
	if HasBookLoaded() {
		t.Error("HasBookLoaded should return false when no book is loaded")
	}

	// 测试有 Book 加载的情况
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Skip("Test file not found, skipping test")
	}

	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}

	if !HasBookLoaded() {
		t.Error("HasBookLoaded should return true when a book is loaded")
	}
}

func TestCloseBook(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Skip("Test file not found, skipping test")
	}

	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}

	// 关闭 Book
	err = CloseBook()
	if err != nil {
		t.Fatalf("CloseBook failed: %v", err)
	}

	// 验证 Book 已关闭
	if currentBook != nil {
		t.Error("currentBook should be nil after CloseBook")
	}
}

func TestGetBookSummary(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Skip("Test file not found, skipping test")
	}

	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}

	// 测试 GetBookSummary
	result, err := GetBookSummary()
	if err != nil {
		t.Fatalf("GetBookSummary failed: %v", err)
	}

	// 验证返回的数据
	if result == nil {
		t.Fatal("GetBookSummary returned nil")
	}

	// 验证数据与 Book 一致
	expectedAccounts := len(currentBook.Accounts)
	if result["accounts"] != expectedAccounts {
		t.Errorf("accounts = %v, want %d", result["accounts"], expectedAccounts)
	}
}

func TestMarkDirty(t *testing.T) {
	// 先加载一个 Book
	testFile := filepath.Join("..", "..", "test_data", "sample.xhb")
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Skip("Test file not found, skipping test")
	}

	_, err := LoadBook(testFile)
	if err != nil {
		t.Fatalf("LoadBook failed: %v", err)
	}

	// 初始状态应该不脏
	if isDirtyFlag != false {
		t.Error("isDirtyFlag should be false after LoadBook")
	}

	// 调用 MarkDirty
	MarkDirty()

	// 验证 isDirty 标志
	if isDirtyFlag != true {
		t.Error("isDirtyFlag should be true after MarkDirty")
	}
}

func TestGetFilePath(t *testing.T) {
	// 测试无路径的情况
	currentFilePath = ""
	if GetFilePath() != "" {
		t.Error("GetFilePath should return empty string when no path is set")
	}

	// 测试有路径的情况
	currentFilePath = "/path/to/test.xhb"
	if GetFilePath() != "/path/to/test.xhb" {
		t.Error("GetFilePath should return the set path")
	}
}

func TestBookProperties(t *testing.T) {
	// 先创建新 Book
	currentBook = nil
	_, err := NewBook()
	if err != nil {
		t.Fatalf("NewBook failed: %v", err)
	}

	// 测试 GetBookProperties
	props, err := GetBookProperties()
	if err != nil {
		t.Fatalf("GetBookProperties failed: %v", err)
	}

	// 验证属性结构
	if props == nil {
		t.Fatal("GetBookProperties returned nil")
	}

	// 验证默认货币
	baseCurrencyID, ok := props["baseCurrencyID"].(int)
	if !ok {
		t.Error("baseCurrencyID should be an int")
	}
	if baseCurrencyID != 0 {
		t.Errorf("baseCurrencyID = %v, want 0", baseCurrencyID)
	}

	// 测试 SetBookProperties
	newTitle := "Test Book"
	err = SetBookProperties(map[string]interface{}{
		"title": newTitle,
	})
	if err != nil {
		t.Fatalf("SetBookProperties failed: %v", err)
	}

	// 验证标题已更新
	if currentBook.Title != newTitle {
		t.Errorf("Title = %v, want %v", currentBook.Title, newTitle)
	}

	// 验证 isDirty 标志
	if isDirtyFlag != true {
		t.Error("isDirtyFlag should be true after SetBookProperties")
	}
}
