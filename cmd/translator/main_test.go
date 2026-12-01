package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nantapop-kj/live-game-translator/internal/capture"
	"github.com/nantapop-kj/live-game-translator/internal/model"
	"github.com/nantapop-kj/live-game-translator/internal/ocr"
)

type fakeSource struct {
	reads []func() (capture.Frame, error)
	calls int
}

func (src *fakeSource) Read(context.Context) (capture.Frame, error) {
	read := src.reads[min(src.calls, len(src.reads)-1)]
	src.calls++

	return read()
}

func (src *fakeSource) Close() error {
	return nil
}

type fakeEngine struct {
	err error
}

func (eng fakeEngine) Recognize(_ context.Context, input ocr.Input) (string, error) {
	if eng.err != nil {
		return "", eng.err
	}

	return input.Hint, nil
}

func (eng fakeEngine) Close() error {
	return nil
}

func frame(hint string) func() (capture.Frame, error) {
	return func() (capture.Frame, error) {
		img := image.NewRGBA(image.Rect(0, 0, 64, 36))
		return capture.Frame{Img: img, Hint: hint}, nil
	}
}

func testConfig() model.Config {
	cfg := model.DefaultConfig()
	cfg.Capture.FPS = 1000

	return cfg
}

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()

	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	return &buf
}

func writeFile(t *testing.T, name, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	return path
}

func writeMockConfig(t *testing.T) string {
	t.Helper()

	script := writeFile(t, "script.txt", "Hello there\n")
	config := `{
		"capture": {"source": "mock", "mock_file": "` + script + `", "fps": 50},
		"translate": {"api_key": "secret"}
	}`

	return writeFile(t, "config.json", config)
}

func assertContains(t *testing.T, out string, wants ...string) {
	t.Helper()

	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("log does not contain %q:\n%s", want, out)
		}
	}
}

func TestMainExitsOnError(t *testing.T) {
	captureLog(t)

	oldArgs, oldExit := os.Args, exit
	t.Cleanup(func() { os.Args, exit = oldArgs, oldExit })

	code := -1
	exit = func(c int) { code = c }
	os.Args = []string{"translator", "-config", "missing.json"}

	main()

	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
}

func TestRunWithMockSource(t *testing.T) {
	logs := captureLog(t)
	config := writeMockConfig(t)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	if err := run(ctx, []string{"-config", config}); err != nil {
		t.Fatalf("run error = %v, want nil", err)
	}

	out := logs.String()
	assertContains(t, out, "config loaded from", `"api_key": "***"`, "text: ", "shutting down")

	if strings.Contains(out, "secret") {
		t.Errorf("log contains the API key:\n%s", out)
	}
}

func TestRunErrors(t *testing.T) {
	captureLog(t)
	gocvConfig := writeFile(t, "gocv.json", `{"capture": {"source": "gocv"}}`)
	tesseractConfig := writeFile(t, "tesseract.json", `{
		"capture": {"mock_file": "`+writeFile(t, "script.txt", "Hello\n")+`"},
		"ocr": {"engine": "tesseract"}
	}`)

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"unknown flag", []string{"-nope"}, "flag provided but not defined"},
		{"missing config", []string{"-config", "missing.json"}, "load config: config file missing.json not found"},
		{"capture unavailable", []string{"-config", gocvConfig}, "start capture: "},
		{"ocr unavailable", []string{"-config", tesseractConfig}, "start ocr: "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := run(context.Background(), tc.args)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("run error = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestRunHelp(t *testing.T) {
	captureLog(t)

	if err := run(context.Background(), []string{"-h"}); err != nil {
		t.Fatalf("run -h error = %v, want nil", err)
	}
}

func TestLogConfigWithoutAPIKey(t *testing.T) {
	logs := captureLog(t)

	logConfig("config.json", model.DefaultConfig())

	assertContains(t, logs.String(), `"api_key": ""`)
}

func TestReadFramesLogsErrorsAndKeepsGoing(t *testing.T) {
	logs := captureLog(t)
	ctx, cancel := context.WithCancel(context.Background())

	src := &fakeSource{
		reads: []func() (capture.Frame, error){
			func() (capture.Frame, error) {
				return capture.Frame{}, errors.New("device busy")
			},
			frame("  Stay\nclose. "),
			func() (capture.Frame, error) {
				cancel()
				return capture.Frame{}, context.Canceled
			},
		},
	}

	readFrames(ctx, src, fakeEngine{}, testConfig())

	assertContains(t, logs.String(), "read frame: device busy", `text: "Stay close."`, "shutting down")
}

func TestReadFramesLogsRecognizeErrors(t *testing.T) {
	logs := captureLog(t)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	src := &fakeSource{reads: []func() (capture.Frame, error){frame("Hello")}}
	eng := fakeEngine{err: errors.New("engine crashed")}

	readFrames(ctx, src, eng, testConfig())

	assertContains(t, logs.String(), "recognize text: engine crashed", "shutting down")
}
