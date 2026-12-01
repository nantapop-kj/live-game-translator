package model

import (
	"fmt"
	"strings"
	"time"
)

type Config struct {
	Capture   CaptureConfig   `json:"capture"`
	OCR       OCRConfig       `json:"ocr"`
	Stabilize StabilizeConfig `json:"stabilize"`
	Translate TranslateConfig `json:"translate"`
	Overlay   OverlayConfig   `json:"overlay"`
}

type CaptureConfig struct {
	Source   string `json:"source"`
	DeviceID int    `json:"device_id"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	FPS      int    `json:"fps"`
	MockFile string `json:"mock_file"`
	ROI      ROI    `json:"roi"`
}

type ROI struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type OCRConfig struct {
	Engine    string  `json:"engine"`
	Lang      string  `json:"lang"`
	Scale     int     `json:"scale"`
	Threshold int     `json:"threshold"`
	Invert    bool    `json:"invert"`
	DiffRatio float64 `json:"diff_ratio"`
}

type StabilizeConfig struct {
	StableMS int `json:"stable_ms"`
	MinChars int `json:"min_chars"`
}

type TranslateConfig struct {
	Endpoint     string            `json:"endpoint"`
	APIKey       string            `json:"api_key"`
	TimeoutMS    int               `json:"timeout_ms"`
	Stream       bool              `json:"stream"`
	ContextLines int               `json:"context_lines"`
	CacheSize    int               `json:"cache_size"`
	Glossary     map[string]string `json:"glossary"`
}

type OverlayConfig struct {
	Addr         string `json:"addr"`
	SettingsFile string `json:"settings_file"`
}

func DefaultConfig() Config {
	return Config{
		Capture: CaptureConfig{
			Source:   "mock",
			DeviceID: 0,
			Width:    1920,
			Height:   1080,
			FPS:      8,
			MockFile: "configs/mock_script.txt",
			ROI: ROI{
				X: 0.10,
				Y: 0.72,
				W: 0.80,
				H: 0.22,
			},
		},
		OCR: OCRConfig{
			Engine:    "mock",
			Lang:      "eng",
			Scale:     2,
			Threshold: 150,
			DiffRatio: 0,
		},
		Stabilize: StabilizeConfig{
			StableMS: 300,
			MinChars: 3,
		},
		Translate: TranslateConfig{
			Endpoint:     "http://localhost:8080/v1/translate",
			TimeoutMS:    15000,
			Stream:       true,
			ContextLines: 3,
			CacheSize:    2000,
		},
		Overlay: OverlayConfig{
			Addr:         ":8090",
			SettingsFile: "configs/settings.json",
		},
	}
}

func (cfg Config) Validate() error {
	var problems []string
	add := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	c := cfg.Capture
	if c.Source != "gocv" && c.Source != "mock" {
		add(`capture.source must be "gocv" or "mock", got %q`, c.Source)
	}
	if c.Source == "mock" && c.MockFile == "" {
		add(`capture.mock_file is required when capture.source is "mock"`)
	}
	if c.Width <= 0 || c.Height <= 0 {
		add("capture.width and capture.height must be greater than 0, got %dx%d", c.Width, c.Height)
	}
	if c.FPS <= 0 {
		add("capture.fps must be greater than 0, got %d", c.FPS)
	}

	roi := c.ROI
	if roi.X < 0 || roi.Y < 0 {
		add("capture.roi.x and capture.roi.y must be 0 or more, got x=%g y=%g", roi.X, roi.Y)
	}
	if roi.W <= 0 || roi.H <= 0 {
		add("capture.roi.w and capture.roi.h must be greater than 0, got w=%g h=%g", roi.W, roi.H)
	}
	if roi.X+roi.W > 1 {
		add("capture.roi goes past the right edge: x+w must be at most 1, got %g", roi.X+roi.W)
	}
	if roi.Y+roi.H > 1 {
		add("capture.roi goes past the bottom edge: y+h must be at most 1, got %g", roi.Y+roi.H)
	}

	o := cfg.OCR
	if o.Engine != "tesseract" && o.Engine != "mock" {
		add(`ocr.engine must be "tesseract" or "mock", got %q`, o.Engine)
	}
	if o.Engine == "tesseract" && o.Lang == "" {
		add(`ocr.lang is required when ocr.engine is "tesseract"`)
	}
	if o.Scale <= 0 {
		add("ocr.scale must be greater than 0, got %d", o.Scale)
	}

	if len(problems) > 0 {
		return fmt.Errorf("invalid values:\n  - %s", strings.Join(problems, "\n  - "))
	}

	return nil
}

func (cfg Config) Interval() time.Duration {
	return time.Second / time.Duration(cfg.Capture.FPS)
}

func (cfg Config) StableFor() time.Duration {
	return time.Duration(cfg.Stabilize.StableMS) * time.Millisecond
}

func (cfg Config) Timeout() time.Duration {
	return time.Duration(cfg.Translate.TimeoutMS) * time.Millisecond
}
