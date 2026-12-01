package pipeline

import (
	"testing"
	"time"
)

func newTestStabilizer() *Stabilizer {
	return &Stabilizer{StableFor: 300 * time.Millisecond, MinChars: 3}
}

func at(ms int) time.Time {
	return time.Unix(0, 0).Add(time.Duration(ms) * time.Millisecond)
}

func TestFeedTypewriter(t *testing.T) {
	stabilizer := newTestStabilizer()
	full := "Hello there"

	for i := 1; i <= len(full); i++ {
		if got, ok := stabilizer.Feed(full[:i], at(i*25)); ok {
			t.Fatalf("Feed(%q) emitted %q while typing, want no emit", full[:i], got)
		}
	}

	typed := len(full) * 25
	if got, ok := stabilizer.Feed(full, at(typed+100)); ok {
		t.Fatalf("Feed at %dms emitted %q before stable, want no emit", typed+100, got)
	}

	got, ok := stabilizer.Feed(full, at(typed+300))
	if !ok || got != full {
		t.Fatalf("Feed at %dms = (%q, %v), want (%q, true)", typed+300, got, ok, full)
	}
}

func TestFeedStableFor(t *testing.T) {
	cases := []struct {
		name string
		ms   int
		want bool
	}{
		{"right after change", 0, false},
		{"just before stable", 299, false},
		{"exactly stable", 300, true},
		{"long after stable", 5000, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stabilizer := newTestStabilizer()
			stabilizer.Feed("Stay close.", at(0))

			if _, ok := stabilizer.Feed("Stay close.", at(tc.ms)); ok != tc.want {
				t.Errorf("Feed at %dms emitted = %v, want %v", tc.ms, ok, tc.want)
			}
		})
	}
}

func TestFeedMinChars(t *testing.T) {
	cases := []struct {
		name string
		text string
		want bool
	}{
		{"empty", "", false},
		{"too short", "ok", false},
		{"spaces do not count", "  o k  ", true},
		{"exactly min", "Hey", true},
		{"thai counts runes", "ไปไหน", true},
		{"thai too short", "ไป", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stabilizer := newTestStabilizer()
			stabilizer.Feed(tc.text, at(0))

			if _, ok := stabilizer.Feed(tc.text, at(1000)); ok != tc.want {
				t.Errorf("Feed(%q) emitted = %v, want %v", tc.text, ok, tc.want)
			}
		})
	}
}

func TestFeedNoDuplicate(t *testing.T) {
	stabilizer := newTestStabilizer()
	stabilizer.Feed("Stay close.", at(0))
	if _, ok := stabilizer.Feed("Stay close.", at(300)); !ok {
		t.Fatal("Feed did not emit stable text, want emit")
	}

	if got, ok := stabilizer.Feed("Stay close.", at(2000)); ok {
		t.Errorf("Feed emitted %q again, want no emit for same text", got)
	}
}

func TestFeedNormalize(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"lowercase", "stay close."},
		{"uppercase", "STAY CLOSE."},
		{"repeated spaces", "Stay    close."},
		{"surrounding spaces", "  Stay close.  "},
		{"newline", "Stay\nclose."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stabilizer := newTestStabilizer()
			stabilizer.Feed("Stay close.", at(0))
			stabilizer.Feed("Stay close.", at(300))

			if got, ok := stabilizer.Feed(tc.text, at(400)); ok {
				t.Errorf("Feed(%q) emitted %q, want no emit for OCR jitter", tc.text, got)
			}
			if _, ok := stabilizer.Feed(tc.text, at(2000)); ok {
				t.Errorf("Feed(%q) emitted after stable, want no emit for same line", tc.text)
			}
		})
	}
}

func TestFeedTrimsOutput(t *testing.T) {
	stabilizer := newTestStabilizer()
	stabilizer.Feed("  Stay close.  ", at(0))

	got, ok := stabilizer.Feed("  Stay close.  ", at(300))
	if !ok || got != "Stay close." {
		t.Errorf("Feed = (%q, %v), want (%q, true)", got, ok, "Stay close.")
	}
}

func TestFeedNextLine(t *testing.T) {
	stabilizer := newTestStabilizer()
	stabilizer.Feed("Stay close.", at(0))
	stabilizer.Feed("Stay close.", at(300))

	stabilizer.Feed("Keep quiet.", at(400))
	got, ok := stabilizer.Feed("Keep quiet.", at(700))
	if !ok || got != "Keep quiet." {
		t.Errorf("Feed = (%q, %v), want (%q, true)", got, ok, "Keep quiet.")
	}
}

func TestPending(t *testing.T) {
	stabilizer := newTestStabilizer()

	steps := []struct {
		name string
		text string
		ms   int
		want bool
	}{
		{"nothing yet", "", 0, false},
		{"shorter than min", "He", 25, false},
		{"typing", "Hell", 50, true},
		{"still typing", "Hello", 75, true},
		{"waiting to be stable", "Hello", 200, true},
		{"emitted", "Hello", 375, false},
		{"same line stays on screen", "Hello", 1000, false},
		{"next line typing", "Bye now", 1100, true},
	}
	for _, step := range steps {
		if step.text != "" {
			stabilizer.Feed(step.text, at(step.ms))
		}

		if got := stabilizer.Pending(); got != step.want {
			t.Errorf("%s: Pending() = %v, want %v", step.name, got, step.want)
		}
	}
}

func TestReset(t *testing.T) {
	stabilizer := newTestStabilizer()
	stabilizer.Feed("Stay close.", at(0))
	stabilizer.Feed("Stay close.", at(300))

	stabilizer.Feed("", at(400))
	stabilizer.Reset()

	stabilizer.Feed("Stay close.", at(500))
	if !stabilizer.Pending() {
		t.Error("Pending() = false after Reset, want true for returning line")
	}

	got, ok := stabilizer.Feed("Stay close.", at(800))
	if !ok || got != "Stay close." {
		t.Errorf("Feed after Reset = (%q, %v), want (%q, true)", got, ok, "Stay close.")
	}
}

func TestWithoutReset(t *testing.T) {
	stabilizer := newTestStabilizer()
	stabilizer.Feed("Stay close.", at(0))
	stabilizer.Feed("Stay close.", at(300))

	stabilizer.Feed("", at(400))
	stabilizer.Feed("Stay close.", at(500))

	if got, ok := stabilizer.Feed("Stay close.", at(800)); ok {
		t.Errorf("Feed emitted %q without Reset, want no emit", got)
	}
}
