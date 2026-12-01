//go:build !tesseract

package ocr

import (
	"errors"

	"github.com/nantapop-kj/live-game-translator/internal/model"
)

func newTesseract(model.OCRConfig) (Engine, error) {
	return nil, errors.New(
		`ocr.engine "tesseract" is not available in this build: rebuild with -tags tesseract (requires Tesseract)`,
	)
}
