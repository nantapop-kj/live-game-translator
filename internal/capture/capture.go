package capture

import (
	"context"
	"fmt"
	"image"

	"github.com/nantapop-kj/live-game-translator/internal/model"
)

type Frame struct {
	Img  image.Image
	Hint string
}

type Source interface {
	Read(ctx context.Context) (Frame, error)
	Close() error
}

func New(cfg model.CaptureConfig) (Source, error) {
	switch cfg.Source {
	case "mock":
		return NewMock(cfg.MockFile)
	case "gocv":
		return newGoCV(cfg)
	default:
		return nil, fmt.Errorf(`capture.source must be "gocv" or "mock", got %q`, cfg.Source)
	}
}
