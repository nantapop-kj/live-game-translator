package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/nantapop-kj/live-game-translator/internal/model"
)

func LoadConfig(path string) (model.Config, error) {
	if path == "" {
		return model.Config{}, errors.New("config file path is empty")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return model.Config{}, fmt.Errorf("config file %s not found", path)
		}
		return model.Config{}, fmt.Errorf("read config file %s: %w", path, err)
	}

	cfg := model.DefaultConfig()
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return model.Config{}, fmt.Errorf("parse config file %s: %w", path, err)
	}

	if err := cfg.Validate(); err != nil {
		return model.Config{}, fmt.Errorf("config file %s has %w", path, err)
	}

	return cfg, nil
}
