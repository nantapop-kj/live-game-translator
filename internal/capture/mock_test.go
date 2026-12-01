package capture

import (
	"context"
	"os"
	"path/filepath"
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

func TestVisibleText(t *testing.T) {
	mock := newTestMock()
	at := func(ms int) time.Time { return mock.start.Add(time.Duration(ms) * time.Millisecond) }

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
		if got := mock.visibleText(at(tc.ms)); got != tc.want {
			t.Errorf("at %dms: got %q, want %q", tc.ms, got, tc.want)
		}
	}
}

func TestVisibleTextMultibyte(t *testing.T) {
	mock := newTestMock()
	mock.lines = []string{"สวัสดี"}
	if got := mock.visibleText(mock.start.Add(20 * time.Millisecond)); got != "สว" {
		t.Errorf("got %q, want %q", got, "สว")
	}
}

func TestNewMockSkipsCommentsAndBlankLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "script.txt")
	if err := os.WriteFile(path, []byte("# comment\n\n  first  \nsecond\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mock, err := NewMock(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(mock.lines) != 2 || mock.lines[0] != "first" || mock.lines[1] != "second" {
		t.Errorf("lines = %q", mock.lines)
	}
}

func TestNewMockErrors(t *testing.T) {
	if _, err := NewMock(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Error("expected error for missing file")
	}
	path := filepath.Join(t.TempDir(), "empty.txt")
	os.WriteFile(path, []byte("# only comments\n"), 0o644)
	if _, err := NewMock(path); err == nil {
		t.Error("expected error for script without lines")
	}
}

func TestReadReturnsImageAndHint(t *testing.T) {
	mock := newTestMock()
	frame, err := mock.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if frame.Img == nil {
		t.Error("expected an image")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := mock.Read(ctx); err == nil {
		t.Error("expected error for cancelled context")
	}
}
