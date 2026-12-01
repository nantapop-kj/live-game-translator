package model

import (
	"strings"
	"testing"
	"time"
)

func TestDefaultConfigIsValid(t *testing.T) {
	if err := DefaultConfig().Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
}

func TestValidateAcceptsRealSources(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Capture.Source = "gocv"
	cfg.Capture.MockFile = ""
	cfg.OCR.Engine = "tesseract"

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
}

func TestValidateErrors(t *testing.T) {
	cases := []struct {
		name   string
		modify func(*Config)
		want   string
	}{
		{
			name:   "unknown source",
			modify: func(c *Config) { c.Capture.Source = "cam" },
			want:   `capture.source must be "gocv" or "mock", got "cam"`,
		},
		{
			name:   "missing mock file",
			modify: func(c *Config) { c.Capture.MockFile = "" },
			want:   "capture.mock_file is required",
		},
		{
			name:   "zero width",
			modify: func(c *Config) { c.Capture.Width = 0 },
			want:   "capture.width and capture.height must be greater than 0, got 0x1080",
		},
		{
			name:   "zero height",
			modify: func(c *Config) { c.Capture.Height = 0 },
			want:   "capture.width and capture.height must be greater than 0, got 1920x0",
		},
		{
			name:   "zero fps",
			modify: func(c *Config) { c.Capture.FPS = 0 },
			want:   "capture.fps must be greater than 0, got 0",
		},
		{
			name:   "negative roi x",
			modify: func(c *Config) { c.Capture.ROI.X = -0.1 },
			want:   "capture.roi.x and capture.roi.y must be 0 or more",
		},
		{
			name:   "negative roi y",
			modify: func(c *Config) { c.Capture.ROI.Y = -0.1 },
			want:   "capture.roi.x and capture.roi.y must be 0 or more",
		},
		{
			name:   "zero roi w",
			modify: func(c *Config) { c.Capture.ROI.W = 0 },
			want:   "capture.roi.w and capture.roi.h must be greater than 0",
		},
		{
			name:   "zero roi h",
			modify: func(c *Config) { c.Capture.ROI.H = 0 },
			want:   "capture.roi.w and capture.roi.h must be greater than 0",
		},
		{
			name:   "roi past right edge",
			modify: func(c *Config) { c.Capture.ROI.X = 0.5 },
			want:   "capture.roi goes past the right edge",
		},
		{
			name:   "roi past bottom edge",
			modify: func(c *Config) { c.Capture.ROI.Y = 0.9 },
			want:   "capture.roi goes past the bottom edge",
		},
		{
			name:   "unknown engine",
			modify: func(c *Config) { c.OCR.Engine = "easyocr" },
			want:   `ocr.engine must be "tesseract" or "mock", got "easyocr"`,
		},
		{
			name: "tesseract without lang",
			modify: func(c *Config) {
				c.OCR.Engine = "tesseract"
				c.OCR.Lang = ""
			},
			want: "ocr.lang is required",
		},
		{
			name:   "zero scale",
			modify: func(c *Config) { c.OCR.Scale = 0 },
			want:   "ocr.scale must be greater than 0, got 0",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := DefaultConfig()
			tc.modify(&cfg)

			err := cfg.Validate()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Validate() = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestValidateListsEveryProblem(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Capture.FPS = 0
	cfg.OCR.Scale = 0

	err := cfg.Validate()
	if err == nil {
		t.Fatal("Validate() = nil, want an error")
	}

	want := "invalid values:\n" +
		"  - capture.fps must be greater than 0, got 0\n" +
		"  - ocr.scale must be greater than 0, got 0"
	if err.Error() != want {
		t.Errorf("Validate() = %q, want %q", err.Error(), want)
	}
}

func TestDurations(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Capture.FPS = 8
	cfg.Stabilize.StableMS = 300
	cfg.Translate.TimeoutMS = 15000

	if got := cfg.Interval(); got != 125*time.Millisecond {
		t.Errorf("Interval() = %v, want 125ms", got)
	}
	if got := cfg.StableFor(); got != 300*time.Millisecond {
		t.Errorf("StableFor() = %v, want 300ms", got)
	}
	if got := cfg.Timeout(); got != 15*time.Second {
		t.Errorf("Timeout() = %v, want 15s", got)
	}
}
