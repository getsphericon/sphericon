package providerexecutor

import (
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

type cachedEntry struct {
	Source   string
	Manifest *integrationv1.ProviderManifest
}

// Cache the binary Protobuf manifest so unknown optional fields survive an app restart.
type diskEntry struct {
	Source   string `json:"source"`
	Manifest []byte `json:"manifest"`
}

func readCache(path string) map[string]cachedEntry {
	cache := make(map[string]cachedEntry)
	if path == "" {
		return cache
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cache
	}
	var records map[string]diskEntry
	if err == nil {
		err = json.Unmarshal(data, &records)
	}
	if err != nil {
		slog.Warn("cannot read the provider catalog cache", "err", err)
		return cache
	}
	for id, record := range records {
		manifest := new(integrationv1.ProviderManifest)
		if err := proto.Unmarshal(record.Manifest, manifest); err != nil ||
			manifest.GetProviderId() != id || manifest.GetDisplayName() == "" {
			continue
		}
		cache[id] = cachedEntry{Source: record.Source, Manifest: manifest}
	}
	return cache
}

func writeCache(path string, entries map[string]cachedEntry) error {
	if path == "" {
		return nil
	}
	records := make(map[string]diskEntry, len(entries))
	for id, entry := range entries {
		value, err := proto.Marshal(entry.Manifest)
		if err != nil {
			return err
		}
		records[id] = diskEntry{Source: entry.Source, Manifest: value}
	}
	data, err := json.Marshal(records)
	if err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".provider-catalog-*")
	if err != nil {
		return err
	}
	defer cleanup.Remove(temporary.Name())
	_, writeErr := temporary.Write(data)
	if err := errors.Join(writeErr, temporary.Close()); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), path)
}
