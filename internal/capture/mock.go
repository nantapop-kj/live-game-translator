package capture

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"os"
	"strings"
	"time"
)

type Mock struct {
	lines    []string
	start    time.Time
	charRate time.Duration
	hold     time.Duration
	gap      time.Duration
}

func NewMock(path string) (*Mock, error) {
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("mock script %s not found", path)
		}
		return nil, fmt.Errorf("read mock script %s: %w", path, err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read mock script %s: %w", path, err)
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf(
			"mock script %s has no dialogue lines (blank lines and lines starting with # are skipped)",
			path,
		)
	}

	return &Mock{
		lines:    lines,
		start:    time.Now(),
		charRate: 25 * time.Millisecond,
		hold:     3 * time.Second,
		gap:      1 * time.Second,
	}, nil
}

func (mock *Mock) Read(ctx context.Context) (Frame, error) {
	if err := ctx.Err(); err != nil {
		return Frame{}, err
	}

	text := mock.visibleText(time.Now())

	return Frame{
		Img:  fakeImage(text),
		Hint: text,
	}, nil
}

func (mock *Mock) Close() error {
	return nil
}

func (mock *Mock) visibleText(now time.Time) string {
	var cycle time.Duration
	for _, line := range mock.lines {
		cycle += mock.lineDuration(line)
	}

	elapsed := now.Sub(mock.start) % cycle
	i := 0
	for elapsed >= mock.lineDuration(mock.lines[i]) {
		elapsed -= mock.lineDuration(mock.lines[i])
		i++
	}

	runes := []rune(mock.lines[i])
	typing := time.Duration(len(runes)) * mock.charRate

	switch {
	case elapsed < typing:
		return string(runes[:int(elapsed/mock.charRate)])
	case elapsed < typing+mock.hold:
		return mock.lines[i]
	default:
		return ""
	}
}

func (mock *Mock) lineDuration(line string) time.Duration {
	typing := time.Duration(len([]rune(line))) * mock.charRate
	return typing + mock.hold + mock.gap
}

func fakeImage(text string) image.Image {
	const w, h = 1280, 720

	var (
		sky    = color.RGBA{0x2B, 0x3A, 0x4C, 0xFF}
		ground = color.RGBA{0x1F, 0x2B, 0x38, 0xFF}
		box    = color.RGBA{0x08, 0x0B, 0x10, 0xFF}
		ink    = color.RGBA{0xF2, 0xF2, 0xF2, 0xFF}
	)

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	fill := func(x0, y0, x1, y1 int, c color.RGBA) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				img.SetRGBA(x, y, c)
			}
		}
	}

	fill(0, 0, w, h*55/100, sky)
	fill(0, h*55/100, w, h, ground)

	bx0, by0, bx1, by1 := w*15/100, h*76/100, w*85/100, h*92/100
	fill(bx0, by0, bx1, by1, box)

	hasher := fnv.New32a()
	x, y := bx0+24, by0+20
	for _, char := range text {
		if char == ' ' {
			x += 8
			continue
		}

		hasher.Write([]byte(string(char)))
		barHeight := 10 + int(hasher.Sum32()%8)
		fill(x, y+18-barHeight, x+6, y+18, ink)

		x += 9
		if x > bx1-30 {
			x, y = bx0+24, y+30
		}
	}

	return img
}
