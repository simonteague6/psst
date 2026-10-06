package psst

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type cachedDataset struct {
	DownloadedAt time.Time       `json:"downloaded_at"`
	Data         json.RawMessage `json:"data"`
}

func readCache(path string) (cachedDataset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return cachedDataset{}, err
	}
	var cached cachedDataset
	if err := json.Unmarshal(data, &cached); err != nil {
		return cachedDataset{}, err
	}
	if cached.DownloadedAt.IsZero() || len(cached.Data) == 0 {
		return cachedDataset{}, errors.New("missing download time or dataset")
	}
	return cached, nil
}

// writeCache replaces a complete cache only after the new copy is durable.
func writeCache(path string, cached cachedDataset) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(cached)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".psst-cache-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := file.Chmod(0600); err != nil {
		file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("replace cache: %w", err)
	}
	return nil
}
