package importer

import (
	"strings"
	"testing"
)

func TestDetectFileTypeIdentifiesXHB(t *testing.T) {
	input := `<homebank v="1.6">
<properties car_cost_unit="1" />
`
	ft, err := DetectFileType(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ft != FileTypeXHB {
		t.Errorf("got %v, want FileTypeXHB", ft)
	}
}

func TestDetectFileTypeIdentifiesXHBWithLeadingWhitespace(t *testing.T) {
	input := `  <homebank v="1.6">
<properties />
`
	ft, err := DetectFileType(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ft != FileTypeXHB {
		t.Errorf("got %v, want FileTypeXHB", ft)
	}
}

func TestDetectFileTypeIdentifiesXHBWithLeadingBlankLines(t *testing.T) {
	input := `

<homebank v="1.6">
`
	ft, err := DetectFileType(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ft != FileTypeXHB {
		t.Errorf("got %v, want FileTypeXHB", ft)
	}
}

func TestDetectFileTypeIdentifiesOFX(t *testing.T) {
	input := `OFXHEADER:100
DATA:OFXSGML
VERSION:102
`
	ft, err := DetectFileType(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ft != FileTypeOFX {
		t.Errorf("got %v, want FileTypeOFX", ft)
	}
}

func TestDetectFileTypeIdentifiesOFXXML(t *testing.T) {
	input := `<?xml version="1.0"?>
<OFX>
<SIGNONMSGSRSV1>
`
	ft, err := DetectFileType(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ft != FileTypeOFX {
		t.Errorf("got %v, want FileTypeOFX", ft)
	}
}

func TestDetectFileTypeIdentifiesQIF(t *testing.T) {
	input := `!Type:Bank
D01/01/2024
T100.00
`
	ft, err := DetectFileType(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ft != FileTypeQIF {
		t.Errorf("got %v, want FileTypeQIF", ft)
	}
}

func TestDetectFileTypeIdentifiesQIFCaseInsensitive(t *testing.T) {
	input := `!type:Bank
D01/01/2024
`
	ft, err := DetectFileType(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ft != FileTypeQIF {
		t.Errorf("got %v, want FileTypeQIF", ft)
	}
}

func TestDetectFileTypeIdentifiesQIFAccount(t *testing.T) {
	input := `!Account
NChecking
TBank
`
	ft, err := DetectFileType(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ft != FileTypeQIF {
		t.Errorf("got %v, want FileTypeQIF", ft)
	}
}

func TestDetectFileTypeReturnsCSVForUnknown(t *testing.T) {
	input := `Date,Payee,Amount
2024-01-01,Grocery,50.00
`
	ft, err := DetectFileType(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ft != FileTypeCSV {
		t.Errorf("got %v, want FileTypeCSV", ft)
	}
}

func TestDetectFileTypeReturnsUnknownForEmpty(t *testing.T) {
	input := ``
	ft, err := DetectFileType(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ft != FileTypeUnknown {
		t.Errorf("got %v, want FileTypeUnknown", ft)
	}
}

func TestDetectFileTypeStringMethod(t *testing.T) {
	tests := []struct {
		ft   FileType
		want string
	}{
		{FileTypeUnknown, "Unknown"},
		{FileTypeXHB, "XHB"},
		{FileTypeOFX, "OFX"},
		{FileTypeQIF, "QIF"},
		{FileTypeCSV, "CSV"},
	}
	for _, tt := range tests {
		if got := tt.ft.String(); got != tt.want {
			t.Errorf("FileType(%d).String() = %q, want %q", tt.ft, got, tt.want)
		}
	}
}
