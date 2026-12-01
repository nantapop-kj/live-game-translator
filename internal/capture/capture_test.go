package capture

import (
	"strings"
	"testing"

	"github.com/nantapop-kj/live-game-translator/internal/model"
)

func TestNewMock(t *testing.T) {
	path := writeScript(t, "Hello\n")

	src, err := New(model.CaptureConfig{Source: "mock", MockFile: path})
	if err != nil {
		t.Fatalf("New error = %v, want nil", err)
	}
	defer src.Close()

	if _, ok := src.(*Mock); !ok {
		t.Errorf("New returned %T, want *Mock", src)
	}
}

func TestNewGoCV(t *testing.T) {
	_, err := New(model.CaptureConfig{Source: "gocv"})

	if err != nil && !strings.Contains(err.Error(), "gocv") {
		t.Errorf("New error = %v, want a gocv related error", err)
	}
}

func TestNewUnknownSource(t *testing.T) {
	_, err := New(model.CaptureConfig{Source: "cam"})

	want := `capture.source must be "gocv" or "mock", got "cam"`
	if err == nil || err.Error() != want {
		t.Errorf("New error = %v, want %q", err, want)
	}
}
