package app

import (
	"context"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func OpenHomeBankFile(ctx context.Context) (string, error) {
	return runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{
		Title: "Open HomeBank File",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "HomeBank Files",
				Pattern:     "*.xhb",
			},
			{
				DisplayName: "All Files",
				Pattern:     "*",
			},
		},
	})
}

func SaveHomeBankFile(ctx context.Context) (string, error) {
	return runtime.SaveFileDialog(ctx, runtime.SaveDialogOptions{
		Title:           "Save HomeBank File",
		DefaultFilename: "my-finances.xhb",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "HomeBank Files",
				Pattern:     "*.xhb",
			},
		},
	})
}

func OpenImportFile(ctx context.Context) (string, error) {
	return runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{
		Title: "Select Import File",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "OFX Files",
				Pattern:     "*.ofx",
			},
			{
				DisplayName: "QIF Files",
				Pattern:     "*.qif",
			},
			{
				DisplayName: "CSV Files",
				Pattern:     "*.csv",
			},
			{
				DisplayName: "All Files",
				Pattern:     "*",
			},
		},
	})
}