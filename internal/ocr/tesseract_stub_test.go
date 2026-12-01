//go:build !tesseract

package ocr

import (
	"strings"
	"testing"

	"github.com/nantapop-kj/live-game-translator/internal/model"
)

func TestTesseractStub(t *testing.T) {
	eng, err := newTesseract(model.OCRConfig{})

	if eng != nil {
		t.Errorf("newTesseract engine = %v, want nil", eng)
	}
	if err == nil || !strings.Contains(err.Error(), "rebuild with -tags tesseract") {
		t.Errorf("newTesseract error = %v, want a hint to rebuild with -tags tesseract", err)
	}
}
