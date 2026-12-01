package pipeline

import (
	"strings"
	"time"
)

type Stabilizer struct {
	StableFor time.Duration
	MinChars  int

	current string
	since   time.Time
	emitted string
}

func (stabilizer *Stabilizer) Feed(text string, now time.Time) (string, bool) {
	norm := normalize(text)
	if norm != stabilizer.current {
		stabilizer.current = norm
		stabilizer.since = now
		return "", false
	}

	switch {
	case len([]rune(norm)) < stabilizer.MinChars:
		return "", false
	case now.Sub(stabilizer.since) < stabilizer.StableFor:
		return "", false
	case norm == stabilizer.emitted:
		return "", false
	}

	stabilizer.emitted = norm

	return strings.TrimSpace(text), true
}

func (stabilizer *Stabilizer) Pending() bool {
	return stabilizer.current != "" &&
		stabilizer.current != stabilizer.emitted &&
		len([]rune(stabilizer.current)) >= stabilizer.MinChars
}

func (stabilizer *Stabilizer) Reset() {
	stabilizer.emitted = ""
}

func normalize(text string) string {
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}
