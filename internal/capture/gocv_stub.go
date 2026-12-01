//go:build !gocv

package capture

import (
	"errors"

	"github.com/nantapop-kj/live-game-translator/internal/model"
)

func newGoCV(model.CaptureConfig) (Source, error) {
	return nil, errors.New(
		`capture.source "gocv" is not available in this build: rebuild with -tags gocv (requires OpenCV)`,
	)
}
