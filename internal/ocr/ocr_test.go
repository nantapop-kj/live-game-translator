package ocr

import (
	"strings"
	"testing"

	"github.com/nantapop-kj/live-game-translator/internal/model"
)

func TestNewMock(t *testing.T) {
	eng, err := New(model.OCRConfig{Engine: "mock"})
	if err != nil {
		t.Fatalf("New error = %v, want nil", err)
	}
	defer eng.Close()

	if _, ok := eng.(Mock); !ok {
		t.Errorf("New returned %T, want Mock", eng)
	}
}

func TestNewTesseract(t *testing.T) {
	_, err := New(model.OCRConfig{Engine: "tesseract", Lang: "eng"})

	if err != nil && !strings.Contains(err.Error(), "tesseract") {
		t.Errorf("New error = %v, want a tesseract related error", err)
	}
}

func TestNewUnknownEngine(t *testing.T) {
	_, err := New(model.OCRConfig{Engine: "easyocr"})

	want := `ocr.engine must be "tesseract" or "mock", got "easyocr"`
	if err == nil || err.Error() != want {
		t.Errorf("New error = %v, want %q", err, want)
	}
}

func TestClean(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"already clean", "Stay close.", "Stay close."},
		{"empty", "", ""},
		{"only spaces", " \t\n ", ""},
		{"multiple lines", "Stay close\nand keep quiet.", "Stay close and keep quiet."},
		{"windows line endings", "Stay close\r\nand keep quiet.", "Stay close and keep quiet."},
		{"repeated spaces", "  Stay    close.  ", "Stay close."},
		{"tabs", "Stay\tclose.", "Stay close."},
		{"box border read as pipe", "| Stay close. |", "Stay close."},
		{"control characters", "Stay\x00 clo\x1bse.", "Stay close."},
		{"zero width characters", "Stay\u200b close\ufeff.", "Stay close."},
		{"replacement character", "Stay \ufffdclose.", "Stay close."},
		{"thai text", "อยู่ใกล้ๆ\nแล้วเงียบไว้", "อยู่ใกล้ๆ แล้วเงียบไว้"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Clean(tc.in); got != tc.want {
				t.Errorf("Clean(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
