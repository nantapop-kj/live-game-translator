package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nantapop-kj/live-game-translator/internal/capture"
	"github.com/nantapop-kj/live-game-translator/internal/storage"
)

func main() {
	configPath := flag.String(
		"config",
		"configs/config.json",
		"path to the config file",
	)
	flag.Parse()
	log.SetFlags(log.Ltime | log.Lmicroseconds)

	cfg, err := storage.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	logged := cfg
	if logged.Translate.APIKey != "" {
		logged.Translate.APIKey = "***"
	}

	data, err := json.MarshalIndent(logged, "", "  ")
	if err != nil {
		log.Fatalf("encode config: %v", err)
	}

	log.Printf("config loaded from %s:\n%s", *configPath, data)
	log.Printf("interval=%s stable_for=%s timeout=%s", cfg.Interval(), cfg.StableFor(), cfg.Timeout())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	src, err := capture.New(cfg.Capture)
	if err != nil {
		log.Fatalf("open capture: %v", err)
	}
	defer src.Close()

	ticker := time.NewTicker(cfg.Interval())
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Println("shutting down")
			return
		case <-ticker.C:
		}

		frame, err := src.Read(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			log.Printf("read frame: %v", err)
			continue
		}
		log.Printf("hint: %q", frame.Hint)
	}
}
