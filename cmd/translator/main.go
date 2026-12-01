package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nantapop-kj/live-game-translator/internal/capture"
	"github.com/nantapop-kj/live-game-translator/internal/imgproc"
	"github.com/nantapop-kj/live-game-translator/internal/model"
	"github.com/nantapop-kj/live-game-translator/internal/ocr"
	"github.com/nantapop-kj/live-game-translator/internal/storage"
)

var exit = os.Exit

func main() {
	log.SetFlags(log.Ltime | log.Lmicroseconds)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		log.Print(err)
		exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("translator", flag.ContinueOnError)
	configPath := flags.String("config", "configs/config.json", "path to the config file")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	cfg, err := storage.LoadConfig(*configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logConfig(*configPath, cfg)

	src, err := capture.New(cfg.Capture)
	if err != nil {
		return fmt.Errorf("start capture: %w", err)
	}
	defer src.Close()

	eng, err := ocr.New(cfg.OCR)
	if err != nil {
		return fmt.Errorf("start ocr: %w", err)
	}
	defer eng.Close()

	readFrames(ctx, src, eng, cfg)

	return nil
}

func logConfig(path string, cfg model.Config) {
	if cfg.Translate.APIKey != "" {
		cfg.Translate.APIKey = "***"
	}

	data, _ := json.MarshalIndent(cfg, "", "  ")

	log.Printf("config loaded from %s:\n%s", path, data)
	log.Printf("interval=%s stable_for=%s timeout=%s", cfg.Interval(), cfg.StableFor(), cfg.Timeout())
}

func readFrames(ctx context.Context, src capture.Source, eng ocr.Engine, cfg model.Config) {
	ticker := time.NewTicker(cfg.Interval())
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("shutting down")
			return
		case <-ticker.C:
		}

		text, err := readText(ctx, src, eng, cfg)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				log.Println("shutting down")
				return
			}
			log.Print(err)
			continue
		}

		log.Printf("text: %q", text)
	}
}

func readText(ctx context.Context, src capture.Source, eng ocr.Engine, cfg model.Config) (string, error) {
	frame, err := src.Read(ctx)
	if err != nil {
		return "", fmt.Errorf("read frame: %w", err)
	}

	gray := imgproc.Crop(frame.Img, cfg.Capture.ROI)
	img := imgproc.Prepare(gray, cfg.OCR.Scale, cfg.OCR.Threshold, cfg.OCR.Invert)

	raw, err := eng.Recognize(ctx, ocr.Input{Img: img, Hint: frame.Hint})
	if err != nil {
		return "", fmt.Errorf("recognize text: %w", err)
	}

	return ocr.Clean(raw), nil
}
