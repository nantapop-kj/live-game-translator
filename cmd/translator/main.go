package main

import (
	"encoding/json"
	"flag"
	"log"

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
}
