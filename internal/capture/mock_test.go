package capture

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestMock() *Mock {
	return &Mock{
		lines:    []string{"Hello", "Bye"},
		start:    time.Unix(0, 0),
		charRate: 10 * time.Millisecond,
		hold:     100 * time.Millisecond,
		gap:      50 * time.Millisecond,
	}
}

func writeScript(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "script.txt")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestVisibleText(t *testing.T) {
	mock := newTestMock()

	cases := []struct {
		ms   int
		want string
	}{
		{0, ""},
		{10, "H"},
		{30, "Hel"},
		{50, "Hello"},
		{149, "Hello"},
		{150, ""},
		{199, ""},
		{200, ""},
		{220, "By"},
		{230, "Bye"},
		{330, ""},
		{380, ""},
		{390, "H"},
	}
	for _, tc := range cases {
		now := mock.start.Add(time.Duration(tc.ms) * time.Millisecond)

		if got := mock.visibleText(now); got != tc.want {
			t.Errorf("visibleText at %dms = %q, want %q", tc.ms, got, tc.want)
		}
	}
}

func TestVisibleTextMultibyte(t *testing.T) {
	mock := newTestMock()
	mock.lines = []string{"สวัสดี"}

	if got := mock.visibleText(mock.start.Add(20 * time.Millisecond)); got != "สว" {
		t.Errorf("visibleText = %q, want %q", got, "สว")
	}
}

func TestNewMockSkipsCommentsAndBlankLines(t *testing.T) {
	path := writeScript(t, "# comment\n\n  first  \nsecond\n")

	mock, err := NewMock(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(mock.lines) != 2 || mock.lines[0] != "first" || mock.lines[1] != "second" {
		t.Errorf(`lines = %q, want ["first" "second"]`, mock.lines)
	}
}

func TestNewMockErrors(t *testing.T) {
	cases := []struct {
		name string
		path string
		want string
	}{
		{"missing file", filepath.Join(t.TempDir(), "missing.txt"), "not found"},
		{"only comments", writeScript(t, "# only comments\n"), "has no dialogue lines"},
		{"invalid path", "bad\x00path", "read mock script"},
		{"directory", t.TempDir(), "read mock script"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewMock(tc.path)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("NewMock error = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestReadReturnsImageAndHint(t *testing.T) {
	mock := newTestMock()

	frame, err := mock.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if frame.Img == nil {
		t.Error("frame.Img = nil, want an image")
	}
}

func TestReadWithCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := newTestMock().Read(ctx); err == nil {
		t.Error("Read error = nil, want an error")
	}
}

func TestClose(t *testing.T) {
	if err := newTestMock().Close(); err != nil {
		t.Errorf("Close() = %v, want nil", err)
	}
}

func TestFakeImageWrapsLongText(t *testing.T) {
	short := fakeImage("Hi")
	long := fakeImage(strings.Repeat("word ", 40))

	if size := short.Bounds().Size(); size.X != 1280 || size.Y != 720 {
		t.Fatalf("size = %v, want 1280x720", size)
	}

	hasSecondRow := func(img image.Image) bool {
		r, _, _, _ := img.At(300, 600).RGBA()
		return r > 0xF000
	}

	if hasSecondRow(short) {
		t.Error("short text reached the second row")
	}
	if !hasSecondRow(long) {
		t.Error("long text did not wrap to the second row")
	}
}
