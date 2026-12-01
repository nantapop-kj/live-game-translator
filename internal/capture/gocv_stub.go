//go:build !gocv

package capture

import (
	"errors"

	"github.com/nantapop-kj/live-game-translator/internal/model"
)

func newGoCV(model.CaptureConfig) (Source, error) {
	return nil, errors.New(`capture.source "gocv" requires building with -tags gocv (and OpenCV installed)`)
}
