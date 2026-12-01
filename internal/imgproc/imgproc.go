package imgproc

import (
	"image"
	"image/draw"

	"github.com/nantapop-kj/live-game-translator/internal/model"
)

func Crop(src image.Image, roi model.ROI) *image.Gray {
	bounds := src.Bounds()
	w, h := float64(bounds.Dx()), float64(bounds.Dy())

	rect := image.Rect(
		bounds.Min.X+int(roi.X*w),
		bounds.Min.Y+int(roi.Y*h),
		bounds.Min.X+int((roi.X+roi.W)*w),
		bounds.Min.Y+int((roi.Y+roi.H)*h),
	).Intersect(bounds)

	dst := image.NewGray(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	draw.Draw(dst, dst.Bounds(), src, rect.Min, draw.Src)

	return dst
}

func Prepare(gray *image.Gray, scale, threshold int, invert bool) *image.Gray {
	var out *image.Gray
	if scale > 1 {
		out = upscale(gray, scale)
	} else {
		out = image.NewGray(image.Rect(0, 0, gray.Rect.Dx(), gray.Rect.Dy()))
		draw.Draw(out, out.Bounds(), gray, gray.Rect.Min, draw.Src)
	}

	if threshold <= 0 && !invert {
		return out
	}

	for i, v := range out.Pix {
		if threshold > 0 {
			if int(v) >= threshold {
				v = 255
			} else {
				v = 0
			}
		}
		if invert {
			v = 255 - v
		}
		out.Pix[i] = v
	}

	return out
}

func Thumb(gray *image.Gray, w, h int) []uint8 {
	out := make([]uint8, w*h)

	gw, gh := gray.Rect.Dx(), gray.Rect.Dy()
	if gw == 0 || gh == 0 {
		return out
	}

	for ty := 0; ty < h; ty++ {
		y0, y1 := cellRange(ty, h, gh)
		for tx := 0; tx < w; tx++ {
			x0, x1 := cellRange(tx, w, gw)

			sum := 0
			for y := y0; y < y1; y++ {
				offset := gray.PixOffset(gray.Rect.Min.X, gray.Rect.Min.Y+y)
				for _, v := range gray.Pix[offset+x0 : offset+x1] {
					sum += int(v)
				}
			}

			out[ty*w+tx] = uint8(sum / ((y1 - y0) * (x1 - x0)))
		}
	}

	return out
}

func DiffRatio(a, b []uint8, tolerance uint8) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 1
	}

	changed := 0
	for i := range a {
		d := int(a[i]) - int(b[i])
		if d < 0 {
			d = -d
		}
		if d > int(tolerance) {
			changed++
		}
	}

	return float64(changed) / float64(len(a))
}

func upscale(src *image.Gray, k int) *image.Gray {
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	dst := image.NewGray(image.Rect(0, 0, sw*k, sh*k))
	if sw == 0 || sh == 0 {
		return dst
	}

	at := func(x, y int) float64 {
		x = min(x, sw-1)
		y = min(y, sh-1)

		return float64(src.Pix[src.PixOffset(src.Rect.Min.X+x, src.Rect.Min.Y+y)])
	}

	for y := 0; y < sh*k; y++ {
		fy := max((float64(y)+0.5)/float64(k)-0.5, 0)
		y0 := int(fy)
		wy := fy - float64(y0)

		for x := 0; x < sw*k; x++ {
			fx := max((float64(x)+0.5)/float64(k)-0.5, 0)
			x0 := int(fx)
			wx := fx - float64(x0)

			v := at(x0, y0)*(1-wx)*(1-wy) +
				at(x0+1, y0)*wx*(1-wy) +
				at(x0, y0+1)*(1-wx)*wy +
				at(x0+1, y0+1)*wx*wy
			dst.Pix[y*dst.Stride+x] = uint8(v + 0.5)
		}
	}

	return dst
}

func cellRange(i, cells, size int) (int, int) {
	start := i * size / cells
	end := (i + 1) * size / cells

	if end <= start {
		end = start + 1
	}

	return start, end
}
