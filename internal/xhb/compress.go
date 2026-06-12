package xhb

import (
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/robinxaix/gohomebank/internal/model"
)

func SaveCompressed(path string, book *model.Book) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	gzWriter := gzip.NewWriter(file)
	defer gzWriter.Close()

	gzWriter.Name = strings.TrimSuffix(path, ".gz")
	gzWriter.Comment = "HomeBank compressed file"

	return WriteStreaming(gzWriter, book)
}

func LoadCompressed(path string) (*model.Book, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return nil, fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gzReader.Close()

	return Read(gzReader)
}

func SaveAuto(path string, book *model.Book) error {
	if strings.HasSuffix(path, ".gz") || strings.HasSuffix(path, ".xhb.gz") {
		return SaveCompressed(path, book)
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()
	return WriteStreaming(file, book)
}

func LoadAuto(path string) (*model.Book, error) {
	if strings.HasSuffix(path, ".gz") || strings.HasSuffix(path, ".xhb.gz") {
		return LoadCompressed(path)
	}
	return LoadFile(path)
}

func Save(w io.Writer, book *model.Book) error {
	return Write(w, book)
}
