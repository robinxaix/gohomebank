package importer

import (
	"bufio"
	"io"
	"strings"
)

type FileType int

const (
	FileTypeUnknown FileType = iota
	FileTypeXHB
	FileTypeOFX
	FileTypeQIF
	FileTypeCSV
)

func (ft FileType) String() string {
	switch ft {
	case FileTypeXHB:
		return "XHB"
	case FileTypeOFX:
		return "OFX"
	case FileTypeQIF:
		return "QIF"
	case FileTypeCSV:
		return "CSV"
	default:
		return "Unknown"
	}
}

// DetectFileType reads the beginning of a file and determines its format.
// It reads up to 48 lines to make the determination.
// Returns FileTypeCSV as the default fallback if no known format is matched.
// Returns FileTypeUnknown if the reader is empty.
func DetectFileType(r io.Reader) (FileType, error) {
	maxLines := 48
	scanner := bufio.NewScanner(r)
	lineNum := 0
	firstNonEmpty := true

	for scanner.Scan() {
		lineNum++
		if lineNum > maxLines {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// XHB: first non-empty line starts with <homebank
		if firstNonEmpty && strings.HasPrefix(strings.ToLower(line), "<homebank") {
			return FileTypeXHB, nil
		}
		firstNonEmpty = false

		// OFX: line starts with OFXHEADER or contains <OFX>
		if strings.HasPrefix(line, "OFXHEADER") || strings.Contains(line, "<OFX>") {
			return FileTypeOFX, nil
		}

		// QIF: line starts with !Type: or !Account (case-insensitive)
		upper := strings.ToUpper(line)
		if strings.HasPrefix(upper, "!TYPE:") || strings.HasPrefix(upper, "!ACCOUNT") {
			return FileTypeQIF, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return FileTypeUnknown, err
	}

	if firstNonEmpty {
		return FileTypeUnknown, nil
	}

	return FileTypeCSV, nil
}
