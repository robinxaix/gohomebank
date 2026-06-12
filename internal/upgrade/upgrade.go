// Package upgrade implements file version upgrade logic for .xhb files,
// mirroring the upgrade chain in HomeBank's hb-xml.c.
package upgrade

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/robinxaix/gohomebank/internal/model"
)

// MaxFileVersion is the maximum supported .xhb file version.
// Files with a version higher than this are rejected.
const MaxFileVersion = 1.6

// ParsedVersion holds the parsed v and d attributes from an .xhb file.
type ParsedVersion struct {
	FileVersion float64 // parsed from v="" attribute
	DataVersion int     // parsed from d="" attribute
}

// ParseVersion parses the raw v and d strings into structured form.
// Special cases from the C code (hb-xml.c:1646-1675):
//   - v="" or v="0.0" => file_version 0.1 (pre-versioning)
//   - v="5.0" (historical mistake) => file_version 1.0
//   - d="" or absent => data_version 0
func ParseVersion(v, d string) ParsedVersion {
	fv := 0.0
	v = strings.TrimSpace(v)
	if v != "" {
		if parsed, err := strconv.ParseFloat(v, 64); err == nil {
			fv = parsed
		}
	}

	// Special cases from C
	if fv == 0.0 {
		fv = 0.1
	} else if fv == 5.0 {
		fv = 1.0
	}

	dv := 0
	d = strings.TrimSpace(d)
	if d != "" {
		if parsed, err := strconv.Atoi(d); err == nil {
			dv = parsed
		}
	}

	return ParsedVersion{
		FileVersion: fv,
		DataVersion: dv,
	}
}

// Result captures what upgrades and sanity checks were applied.
type Result struct {
	UpgradesApplied []string
	SanityNeeded    bool
	Report          *model.ConsistencyReport
}

// Apply runs version-specific upgrade functions on the Book, followed by
// a sanity check if needed. Returns a Result describing what was done.
// Returns an error if the file version is too new (> 1.6).
func Apply(book *model.Book) (*Result, error) {
	ver := ParseVersion(book.Version, book.DataVersion)

	if ver.FileVersion > MaxFileVersion {
		return nil, fmt.Errorf("file version %.1f is newer than supported (%.1f)", ver.FileVersion, MaxFileVersion)
	}

	result := &Result{}
	dosanity := false

	// File-version-based upgrades (v0.1 - v1.0 block)
	// These are gated together in the C code
	if ver.FileVersion <= 1.0 {
		if ver.FileVersion <= 0.1 {
			toV02(book, result)
		}
		if ver.FileVersion <= 0.2 {
			dosanity = true // v03: just consistency
		}
		if ver.FileVersion <= 0.3 {
			toV04(book, result)
		}
		if ver.FileVersion <= 0.4 {
			dosanity = true // v05: just consistency
		}
		if ver.FileVersion <= 0.5 {
			toV06(book, result)
			toLowerV06(book, result)
			dosanity = true
		}
		if ver.FileVersion <= 0.6 {
			toV07(book, result)
			// C calls hbfile_sanity_check() immediately after v07
			result.Report = book.SanityCheck()
			result.SanityNeeded = true
		}
		if ver.FileVersion <= 0.7 {
			dosanity = true // v08: just consistency
		}
		if ver.FileVersion <= 0.8 {
			dosanity = true
		}
		if ver.FileVersion <= 0.9 {
			toV10(book, result)
			dosanity = true
		}
		if ver.FileVersion <= 1.0 {
			toV11(book, result)
			dosanity = true
		}
	}

	// Data-version-based upgrades (always evaluated, outside the <= 1.0 block)
	if ver.DataVersion <= 50005 {
		dosanity = true
	}
	if ver.FileVersion <= 1.1 {
		toV12(book, result)
		dosanity = true
	}
	if ver.DataVersion <= 50106 {
		toV12_7(book, result)
	}
	if ver.FileVersion < 1.3 {
		toV13(book, result)
		dosanity = true
	}
	if ver.DataVersion <= 50203 {
		dosanity = true // fix payee default int xfer
	}
	if ver.FileVersion < 1.4 {
		toV14(book, result)
		dosanity = true
	}
	if ver.DataVersion < 50402 {
		dosanity = true // fix income txn flag
	}
	if ver.DataVersion < 50600 {
		toV14_12(book, result)
	}
	if ver.DataVersion < 50604 {
		dosanity = true // fix tag name spaces
	}
	if ver.DataVersion < 50900 {
		toV14_59(book, result)
	}
	if ver.DataVersion == 50900 || ver.DataVersion == 50901 {
		toV14_592(book, result)
	}
	if ver.DataVersion < 50904 {
		toV14_595(book, result)
	}

	// Final sanity check
	if dosanity {
		result.SanityNeeded = true
		result.Report = book.SanityCheck()
	}

	return result, nil
}

func record(result *Result, name string) {
	result.UpgradesApplied = append(result.UpgradesApplied, name)
}
