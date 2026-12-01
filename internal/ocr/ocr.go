package ocr

import (
	"context"
	"fmt"
	"image"
	"strings"
	"unicode"

	"github.com/nantapop-kj/live-game-translator/internal/model"
)

type Input struct {
	Img  *image.Gray
	Hint string
}

type Engine interface {
	Recognize(ctx context.Context, input Input) (string, error)
	Close() error
}

func New(cfg model.OCRConfig) (Engine, error) {
	switch cfg.Engine {
	case "mock":
		return Mock{}, nil
	case "tesseract":
		return newTesseract(cfg)
	default:
		return nil, fmt.Errorf(`ocr.engine must be "tesseract" or "mock", got %q`, cfg.Engine)
	}
}

func Clean(text string) string {
	text = strings.Map(func(char rune) rune {
		switch {
		case unicode.IsSpace(char), char == '|':
			return ' '
		case unicode.IsControl(char), unicode.Is(unicode.Cf, char), char == unicode.ReplacementChar:
			return -1
		default:
			return char
		}
	}, text)

	return strings.Join(strings.Fields(text), " ")
}
