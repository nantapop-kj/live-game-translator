//go:build !gocv

package capture

import (
	"strings"
	"testing"

	"github.com/nantapop-kj/live-game-translator/internal/model"
)

func TestGoCVStub(t *testing.T) {
	src, err := newGoCV(model.CaptureConfig{})

	if src != nil {
		t.Errorf("newGoCV source = %v, want nil", src)
	}
	if err == nil || !strings.Contains(err.Error(), "rebuild with -tags gocv") {
		t.Errorf("newGoCV error = %v, want a hint to rebuild with -tags gocv", err)
	}
}
