package app

import (
	"context"
	"fmt"

	"github.com/robinxaix/gohomebank/internal/report"
)

// BookService exposes book management to the frontend
type BookService struct {
	ctx context.Context
}

func NewBookService() *BookService {
	return &BookService{}
}

func (b *BookService) startup(ctx context.Context) {
	b.ctx = ctx
}

func (b *BookService) LoadBook(path string) (map[string]interface{}, error) {
	return LoadBook(path)
}

func (b *BookService) SaveBook(path string) error {
	return SaveBook(path)
}

func (b *BookService) GetBookSummary() (map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}
	return GetBookSummary()
}

func (b *BookService) NewBook() (map[string]interface{}, error) {
	return NewBook()
}

func (b *BookService) CloseBook() error {
	return CloseBook()
}

func (b *BookService) GetBookProperties() (map[string]interface{}, error) {
	if currentBook == nil {
		return nil, fmt.Errorf("no book loaded")
	}
	return GetBookProperties()
}

func (b *BookService) SetBookProperties(props map[string]interface{}) error {
	if currentBook == nil {
		return fmt.Errorf("no book loaded")
	}
	return SetBookProperties(props)
}

func (b *BookService) GetFilePath() string {
	return GetFilePath()
}

func (b *BookService) HasBookLoaded() bool {
	return HasBookLoaded()
}

func (b *BookService) IsDirty() bool {
	return IsDirty()
}

func (b *BookService) MarkDirty() {
	MarkDirty()
}

func (b *BookService) LoadBookFromContent(content string, filename string) (map[string]interface{}, error) {
	return LoadBookFromContent(content, filename)
}

func (b *BookService) SaveBookToString() (string, error) {
	return SaveBookToString()
}

// AccountService exposes account operations to the frontend
type AccountService struct {
	ctx context.Context
}

func NewAccountService() *AccountService {
	return &AccountService{}
}

func (a *AccountService) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *AccountService) GetAccounts() ([]map[string]interface{}, error) {
	return GetAccounts()
}

func (a *AccountService) GetAccountGroups() ([]map[string]interface{}, error) {
	return GetGroups()
}

func (a *AccountService) GetAccountBalances() ([]map[string]interface{}, error) {
	return GetAccountBalances()
}

func (a *AccountService) GetAccountBalancesByType(accountID int) (map[string]interface{}, error) {
	return GetAccountBalancesByType(accountID)
}

func (a *AccountService) GetAccountByID(id int) (map[string]interface{}, error) {
	return GetAccountByID(id)
}

func (a *AccountService) AddAccount(data map[string]interface{}) error {
	return AddAccount(data)
}

func (a *AccountService) UpdateAccount(id int, data map[string]interface{}) error {
	return UpdateAccount(id, data)
}

func (a *AccountService) DeleteAccount(id int) error {
	return DeleteAccount(id)
}

func (a *AccountService) GetGroups() ([]map[string]interface{}, error) {
	return GetGroups()
}

func (a *AccountService) AddGroup(data map[string]interface{}) error {
	return AddGroup(data)
}

func (a *AccountService) UpdateGroup(id int, data map[string]interface{}) error {
	return UpdateGroup(id, data)
}

func (a *AccountService) DeleteGroup(id int) error {
	return DeleteGroup(id)
}

func (a *AccountService) GetCurrencies() ([]map[string]interface{}, error) {
	return GetCurrencies()
}

func (a *AccountService) GetBaseCurrency() (map[string]interface{}, error) {
	return GetBaseCurrency()
}

// TransactionService exposes transaction operations to the frontend
type TransactionService struct {
	ctx context.Context
}

func NewTransactionService() *TransactionService {
	return &TransactionService{}
}

func (t *TransactionService) startup(ctx context.Context) {
	t.ctx = ctx
}

func (t *TransactionService) GetTransactions(filter *report.TransactionFilter) ([]map[string]interface{}, error) {
	return GetTransactions(filter)
}

func (t *TransactionService) GetTransactionsByAccount(accountID int) ([]map[string]interface{}, error) {
	return GetTransactionsByAccount(accountID)
}

func (t *TransactionService) GetTransactionByIndex(index int) (map[string]interface{}, error) {
	return GetTransactionByIndex(index)
}

func (t *TransactionService) AddTransaction(data map[string]interface{}) (int, error) {
	return AddTransaction(data)
}

func (t *TransactionService) UpdateTransaction(index int, data map[string]interface{}) error {
	return UpdateTransaction(index, data)
}

func (t *TransactionService) DeleteTransaction(index int) error {
	return DeleteTransaction(index)
}

func (t *TransactionService) ToggleStatus(index int) error {
	return ToggleTransactionStatus(index)
}

func (t *TransactionService) GetSplits(index int) ([]map[string]interface{}, error) {
	return GetSplits(index)
}

func (t *TransactionService) AddSplit(index int, data map[string]interface{}) error {
	return AddSplit(index, data)
}

func (t *TransactionService) UpdateSplit(index int, splitIndex int, data map[string]interface{}) error {
	return UpdateSplit(index, splitIndex, data)
}

func (t *TransactionService) DeleteSplit(index int, splitIndex int) error {
	return DeleteSplit(index, splitIndex)
}

func (t *TransactionService) AddTransfer(data map[string]interface{}) (int, error) {
	return AddTransfer(data)
}

// ReportService exposes reporting operations to the frontend
type ReportService struct {
	ctx context.Context
}

func NewReportService() *ReportService {
	return &ReportService{}
}

func (r *ReportService) startup(ctx context.Context) {
	r.ctx = ctx
}

func (r *ReportService) GetBalanceReport() ([]map[string]interface{}, error) {
	return GetBalanceReport()
}

func (r *ReportService) GetCategoryReport() ([]map[string]interface{}, error) {
	return GetCategoryReport()
}

func (r *ReportService) GetMonthlyReport(interval string) ([]map[string]interface{}, error) {
	return GetMonthlyReport(interval)
}

func (r *ReportService) GetIncomeExpenseReport() (map[string]interface{}, error) {
	return GetIncomeExpenseReport()
}

func (r *ReportService) GetAccountTotals() ([]map[string]interface{}, error) {
	return GetAccountTotals()
}

func (r *ReportService) GetTypeTotals() ([]map[string]interface{}, error) {
	return GetTypeTotals()
}

func (r *ReportService) GetMonthlyIncomeExpenseReport() ([]map[string]interface{}, error) {
	return GetMonthlyIncomeExpenseReport()
}

func (r *ReportService) GetBudgetReport() ([]map[string]interface{}, error) {
	return GetBudgetReport()
}

func (r *ReportService) GetCategoryIncomeExpenseReport() ([]map[string]interface{}, error) {
	return GetCategoryIncomeExpenseReport()
}

func (r *ReportService) GetCategoryTrendReport(months []int) ([]map[string]interface{}, error) {
	return GetCategoryTrendReport(months)
}

func (r *ReportService) GetTrendReport() ([]map[string]interface{}, error) {
	return GetTrendReport()
}

func (r *ReportService) GetStatisticsReport() ([]map[string]interface{}, error) {
	return GetStatisticsReport()
}

func (r *ReportService) GetVehicleReport() ([]map[string]interface{}, error) {
	return GetVehicleReport()
}

// CategoryService exposes category operations to the frontend
type CategoryService struct {
	ctx context.Context
}

func NewCategoryService() *CategoryService {
	return &CategoryService{}
}

func (c *CategoryService) startup(ctx context.Context) {
	c.ctx = ctx
}

func (c *CategoryService) GetCategories() ([]map[string]interface{}, error) {
	return GetCategories()
}

func (c *CategoryService) AddCategory(data map[string]interface{}) error {
	return AddCategory(data)
}

func (c *CategoryService) UpdateCategory(id int, data map[string]interface{}) error {
	return UpdateCategory(id, data)
}

func (c *CategoryService) DeleteCategory(id int) error {
	return DeleteCategory(id)
}

func (c *CategoryService) SetCategoryBudget(id int, month int, budget string) error {
	return SetCategoryBudget(id, month, budget)
}

// PayeeService exposes payee operations to the frontend
type PayeeService struct {
	ctx context.Context
}

func NewPayeeService() *PayeeService {
	return &PayeeService{}
}

func (p *PayeeService) startup(ctx context.Context) {
	p.ctx = ctx
}

func (p *PayeeService) GetPayees() ([]map[string]interface{}, error) {
	return GetPayees()
}

func (p *PayeeService) AddPayee(data map[string]interface{}) error {
	return AddPayee(data)
}

func (p *PayeeService) UpdatePayee(id int, data map[string]interface{}) error {
	return UpdatePayee(id, data)
}

func (p *PayeeService) DeletePayee(id int) error {
	return DeletePayee(id)
}

// TagService exposes tag operations to the frontend
type TagService struct {
	ctx context.Context
}

func NewTagService() *TagService {
	return &TagService{}
}

func (t *TagService) startup(ctx context.Context) {
	t.ctx = ctx
}

func (t *TagService) GetTags() ([]map[string]interface{}, error) {
	return GetTags()
}

func (t *TagService) AddTag(data map[string]interface{}) error {
	return AddTag(data)
}

func (t *TagService) UpdateTag(id int, data map[string]interface{}) error {
	return UpdateTag(id, data)
}

func (t *TagService) DeleteTag(id int) error {
	return DeleteTag(id)
}

// AssignmentService exposes assignment operations to the frontend
type AssignmentService struct {
	ctx context.Context
}

func NewAssignmentService() *AssignmentService {
	return &AssignmentService{}
}

func (a *AssignmentService) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *AssignmentService) GetAssignments() ([]map[string]interface{}, error) {
	return GetAssignments()
}

func (a *AssignmentService) AddAssignment(data map[string]interface{}) error {
	return AddAssignment(data)
}

func (a *AssignmentService) UpdateAssignment(id int, data map[string]interface{}) error {
	return UpdateAssignment(id, data)
}

func (a *AssignmentService) DeleteAssignment(id int) error {
	return DeleteAssignment(id)
}

func (a *AssignmentService) AutoAssignTransaction(transactionID int) error {
	return AutoAssignTransaction(transactionID)
}

// PreferenceService exposes preference operations to the frontend
type PreferenceService struct {
	ctx context.Context
}

func NewPreferenceService() *PreferenceService {
	return &PreferenceService{}
}

func (p *PreferenceService) startup(ctx context.Context) {
	p.ctx = ctx
}

func (p *PreferenceService) GetPreferences() (map[string]interface{}, error) {
	return GetPreferences()
}

func (p *PreferenceService) SetPreferences(prefs map[string]interface{}) error {
	return SetPreferences(prefs)
}

func (p *PreferenceService) GetDictionaries() (map[string]interface{}, error) {
	return GetDictionaries()
}

// FavoriteService exposes favorite/scheduled transaction operations to the frontend
type FavoriteService struct {
	ctx context.Context
}

func NewFavoriteService() *FavoriteService {
	return &FavoriteService{}
}

func (f *FavoriteService) startup(ctx context.Context) {
	f.ctx = ctx
}

func (f *FavoriteService) GetFavorites() ([]map[string]interface{}, error) {
	return GetFavorites()
}

func (f *FavoriteService) AddFavorite(data map[string]interface{}) error {
	return AddFavorite(data)
}

func (f *FavoriteService) UpdateFavorite(id int, data map[string]interface{}) error {
	return UpdateFavorite(id, data)
}

func (f *FavoriteService) DeleteFavorite(id int) error {
	return DeleteFavorite(id)
}

func (f *FavoriteService) PostScheduledTransactions(asOfDate int) ([]map[string]interface{}, error) {
	return PostScheduledTransactions(asOfDate)
}

func (f *FavoriteService) GetUpcomingScheduledTransactions(asOfDate int) ([]map[string]interface{}, error) {
	return GetUpcomingScheduledTransactions(asOfDate)
}

// ImportService exposes import operations to the frontend
type ImportService struct {
	ctx context.Context
}

func NewImportService() *ImportService {
	return &ImportService{}
}

func (i *ImportService) startup(ctx context.Context) {
	i.ctx = ctx
}

func (i *ImportService) ImportFile(filePath string, accountID int, payeeID int, categoryID int) (map[string]interface{}, error) {
	return ImportFile(filePath, accountID, payeeID, categoryID)
}

func (i *ImportService) DetectFileType(filePath string) (string, error) {
	return DetectFileType(filePath)
}

func (i *ImportService) PreviewImportFile(filePath string) ([]map[string]interface{}, error) {
	return PreviewImportFile(filePath)
}

func (i *ImportService) PreviewImportFileContent(content string, fileName string) ([]map[string]interface{}, error) {
	return PreviewImportFileContent(content, fileName)
}

func (i *ImportService) ImportFileContent(content string, fileName string, accountID int, payeeID int, categoryID int) (map[string]interface{}, error) {
	return ImportFileContent(content, fileName, accountID, payeeID, categoryID)
}

// DialogService exposes file dialog operations to the frontend
type DialogService struct {
	ctx context.Context
}

func NewDialogService() *DialogService {
	return &DialogService{}
}

func (d *DialogService) startup(ctx context.Context) {
	d.ctx = ctx
}

func (d *DialogService) OpenHomeBankFile() (string, error) {
	return OpenHomeBankFile(d.ctx)
}

func (d *DialogService) SaveHomeBankFile() (string, error) {
	return SaveHomeBankFile(d.ctx)
}

func (d *DialogService) OpenImportFile() (string, error) {
	return OpenImportFile(d.ctx)
}
