package imgproc

import (
	"image"
	"image/color"
	"testing"

	"github.com/nantapop-kj/live-game-translator/internal/model"
)

var dialogueROI = model.ROI{
	X: 0.10,
	Y: 0.72,
	W: 0.80,
	H: 0.22,
}

func fillRect(img *image.RGBA, r image.Rectangle, c color.Color) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.Set(x, y, c)
		}
	}
}

func newGray(w, h int, pix ...uint8) *image.Gray {
	gray := image.NewGray(image.Rect(0, 0, w, h))
	copy(gray.Pix, pix)
	return gray
}

func TestCropPosition(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 200, 100))
	fillRect(src, image.Rect(40, 60, 120, 80), color.White)

	gray := Crop(src, model.ROI{X: 0.2, Y: 0.6, W: 0.4, H: 0.2})
	if gray.Rect.Dx() != 80 || gray.Rect.Dy() != 20 {
		t.Fatalf("size = %v, want 80x20", gray.Rect.Size())
	}
	for i, v := range gray.Pix {
		if v != 255 {
			t.Fatalf("pixel %d = %d, want 255 (crop is off position)", i, v)
		}
	}

	outside := Crop(src, model.ROI{X: 0, Y: 0, W: 0.2, H: 0.6})
	for i, v := range outside.Pix {
		if v != 0 {
			t.Fatalf("pixel %d = %d, want 0", i, v)
		}
	}
}

func TestCropNonZeroOrigin(t *testing.T) {
	src := image.NewRGBA(image.Rect(100, 100, 300, 200))
	fillRect(src, image.Rect(200, 150, 300, 200), color.White)

	gray := Crop(src, model.ROI{X: 0.5, Y: 0.5, W: 0.5, H: 0.5})
	if gray.Rect.Dx() != 100 || gray.Rect.Dy() != 50 {
		t.Fatalf("size = %v, want 100x50", gray.Rect.Size())
	}
	if gray.Pix[0] != 255 {
		t.Fatalf("first pixel = %d, want 255 (crop is off position)", gray.Pix[0])
	}
}

func TestCropConvertsToGray(t *testing.T) {
	red := color.RGBA{0xFF, 0x00, 0x00, 0xFF}
	src := image.NewRGBA(image.Rect(0, 0, 10, 10))
	fillRect(src, src.Bounds(), red)

	gray := Crop(src, model.ROI{X: 0, Y: 0, W: 1, H: 1})

	want := color.GrayModel.Convert(red).(color.Gray).Y
	if gray.Pix[0] != want {
		t.Fatalf("gray = %d, want %d", gray.Pix[0], want)
	}
}

func TestPrepare(t *testing.T) {
	gray := newGray(4, 2, 10, 100, 200, 250, 10, 100, 200, 250)

	scaled := Prepare(gray, 2, 0, false)
	if scaled.Rect.Dx() != 8 || scaled.Rect.Dy() != 4 {
		t.Fatalf("scaled size = %v, want 8x4", scaled.Rect.Size())
	}

	binary := Prepare(gray, 1, 150, false)
	if got := binary.Pix[:4]; got[0] != 0 || got[1] != 0 || got[2] != 255 || got[3] != 255 {
		t.Fatalf("threshold pixels = %v, want [0 0 255 255]", got)
	}

	inverted := Prepare(gray, 1, 150, true)
	if got := inverted.Pix[:4]; got[0] != 255 || got[1] != 255 || got[2] != 0 || got[3] != 0 {
		t.Fatalf("threshold+invert pixels = %v, want [255 255 0 0]", got)
	}

	invertOnly := Prepare(gray, 1, 0, true)
	if invertOnly.Pix[0] != 245 {
		t.Fatalf("invert-only pixel = %d, want 245", invertOnly.Pix[0])
	}
}

func TestPrepareEmptyImage(t *testing.T) {
	out := Prepare(newGray(0, 0), 2, 0, false)
	if out.Rect.Dx() != 0 || out.Rect.Dy() != 0 {
		t.Fatalf("size = %v, want 0x0", out.Rect.Size())
	}
}

func TestPrepareDoesNotModifyInput(t *testing.T) {
	gray := newGray(2, 1, 10, 200)

	Prepare(gray, 1, 128, true)

	if gray.Pix[0] != 10 || gray.Pix[1] != 200 {
		t.Fatalf("input pixels = %v, want [10 200] (Prepare modified its input)", gray.Pix)
	}
}

func TestThumbAverages(t *testing.T) {
	gray := newGray(4, 2, 0, 100, 200, 200, 0, 100, 0, 0)

	thumb := Thumb(gray, 2, 1)
	if thumb[0] != 50 || thumb[1] != 100 {
		t.Fatalf("thumb = %v, want [50 100]", thumb)
	}
}

func TestThumbSmallerThanGrid(t *testing.T) {
	gray := newGray(2, 1, 80, 160)

	thumb := Thumb(gray, 4, 2)
	for i, v := range thumb {
		if v == 0 {
			t.Fatalf("cell %d = 0, want a non-zero average (thumb %v)", i, thumb)
		}
	}
}

func TestThumbEmpty(t *testing.T) {
	thumb := Thumb(newGray(0, 0), 64, 16)
	if len(thumb) != 64*16 {
		t.Fatalf("len = %d, want %d", len(thumb), 64*16)
	}
}

func TestSameImageHasZeroDiff(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1280, 720))
	fillRect(src, image.Rect(200, 560, 900, 600), color.White)

	a := Thumb(Crop(src, dialogueROI), 64, 16)
	b := Thumb(Crop(src, dialogueROI), 64, 16)

	if got := DiffRatio(a, b, 0); got != 0 {
		t.Fatalf("DiffRatio = %v, want 0", got)
	}
}

func TestSingleLetterIsAChange(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1280, 720))
	before := Thumb(Crop(src, dialogueROI), 64, 16)

	fillRect(src, image.Rect(300, 580, 306, 594), color.White)
	after := Thumb(Crop(src, dialogueROI), 64, 16)

	if ratio := DiffRatio(before, after, 12); ratio <= 0 {
		t.Fatalf("DiffRatio = %v, want > 0 (one new letter was not detected)", ratio)
	}
}

func TestChangeOutsideROIIsIgnored(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1280, 720))
	before := Thumb(Crop(src, dialogueROI), 64, 16)

	fillRect(src, image.Rect(0, 0, 1280, 300), color.White)
	after := Thumb(Crop(src, dialogueROI), 64, 16)

	if ratio := DiffRatio(before, after, 0); ratio != 0 {
		t.Fatalf("DiffRatio = %v, want 0 (a change outside the ROI was counted)", ratio)
	}
}

func TestDiffRatio(t *testing.T) {
	cases := []struct {
		name      string
		a, b      []uint8
		tolerance uint8
		want      float64
	}{
		{"identical", []uint8{1, 2, 3, 4}, []uint8{1, 2, 3, 4}, 0, 0},
		{"within tolerance", []uint8{100, 100}, []uint8{110, 90}, 10, 0},
		{"half changed", []uint8{0, 0, 0, 0}, []uint8{0, 0, 255, 255}, 10, 0.5},
		{"all changed", []uint8{0, 255}, []uint8{255, 0}, 10, 1},
		{"length mismatch", []uint8{0}, []uint8{0, 0}, 0, 1},
		{"empty", nil, nil, 0, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DiffRatio(tc.a, tc.b, tc.tolerance); got != tc.want {
				t.Errorf("DiffRatio = %v, want %v", got, tc.want)
			}
		})
	}
}
