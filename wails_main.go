package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"

	"github.com/robinxaix/gohomebank/internal/app"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	bookService := app.NewBookService()
	accountService := app.NewAccountService()
	transactionService := app.NewTransactionService()
	reportService := app.NewReportService()
	categoryService := app.NewCategoryService()
	payeeService := app.NewPayeeService()
	tagService := app.NewTagService()
	assignmentService := app.NewAssignmentService()
	preferenceService := app.NewPreferenceService()
	favoriteService := app.NewFavoriteService()
	importService := app.NewImportService()
	dialogService := app.NewDialogService()

	err := wails.Run(&options.App{
		Title:  "GoHomeBank",
		Width:  1280,
		Height: 800,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 30, G: 30, B: 46, A: 1},
		Bind: []interface{}{
			bookService,
			accountService,
			transactionService,
			reportService,
			categoryService,
			payeeService,
			tagService,
			assignmentService,
			preferenceService,
			favoriteService,
			importService,
			dialogService,
		},
		Mac: &mac.Options{
			TitleBar: mac.TitleBarDefault(),
			Appearance: mac.NSAppearanceNameDarkAqua,
			WebviewIsTransparent: false,
			WindowIsTranslucent: false,
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}