package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nantapop-kj/live-game-translator/internal/model"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestLoadConfigOverlaysDefaults(t *testing.T) {
	path := writeConfig(t, `{
		"capture": {"source": "gocv", "fps": 10},
		"ocr": {"engine": "tesseract"}
	}`)

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig error = %v, want nil", err)
	}

	if cfg.Capture.Source != "gocv" || cfg.Capture.FPS != 10 || cfg.OCR.Engine != "tesseract" {
		t.Errorf("values from the file were not applied: %+v", cfg)
	}

	defaults := model.DefaultConfig()
	if cfg.Capture.ROI != defaults.Capture.ROI || cfg.Overlay.Addr != defaults.Overlay.Addr {
		t.Errorf("missing fields did not keep their defaults: %+v", cfg)
	}
}

func TestLoadConfigErrors(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.json")

	cases := []struct {
		name string
		path string
		want string
	}{
		{"empty path", "", "config file path is empty"},
		{"missing file", missing, "config file " + missing + " not found"},
		{"directory", dir, "read config file " + dir + ": "},
		{"invalid json", writeConfig(t, `{"capture": `), "parse config file "},
		{"unknown field", writeConfig(t, `{"capturex": {}}`), `unknown field "capturex"`},
		{"invalid value", writeConfig(t, `{"capture": {"fps": 0}}`), "has invalid values:\n  - capture.fps"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := LoadConfig(tc.path)

			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("LoadConfig error = %v, want it to contain %q", err, tc.want)
			}
			if cfg.Capture.Source != "" {
				t.Errorf("LoadConfig returned a non-empty config on error: %+v", cfg)
			}
		})
	}
}
