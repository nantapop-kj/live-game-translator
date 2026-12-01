package ocr

import (
	"context"
	"image"
	"testing"
)

func TestMockReturnsHint(t *testing.T) {
	input := Input{
		Img:  image.NewGray(image.Rect(0, 0, 10, 10)),
		Hint: "Stay close.",
	}

	got, err := Mock{}.Recognize(context.Background(), input)
	if err != nil {
		t.Fatalf("Recognize error = %v, want nil", err)
	}
	if got != input.Hint {
		t.Errorf("Recognize = %q, want %q", got, input.Hint)
	}
}

func TestMockWithCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := (Mock{}).Recognize(ctx, Input{Hint: "Stay close."}); err == nil {
		t.Error("Recognize error = nil, want an error")
	}
}

func TestMockClose(t *testing.T) {
	if err := (Mock{}).Close(); err != nil {
		t.Errorf("Close() = %v, want nil", err)
	}
}
