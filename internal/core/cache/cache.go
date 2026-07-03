package cache

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/detasar/webcli/internal/core/site"
)

type Store struct {
	Root string
}

type Manifest struct {
	Site          string    `json:"site"`
	BuiltAt       time.Time `json:"built_at"`
	DocCount      int       `json:"doc_count"`
	Source        string    `json:"source"`
	DocsPath      string    `json:"docs_path"`
	SchemaVersion string    `json:"schema_version"`
}

func (s Store) siteDir(siteID string) string {
	return filepath.Join(s.Root, siteID)
}

func (s Store) IndexPath(siteID string) string {
	return filepath.Join(s.siteDir(siteID), "index.jsonl")
}

func (s Store) ManifestPath(siteID string) string {
	return filepath.Join(s.siteDir(siteID), "manifest.json")
}

func (s Store) WriteIndex(siteID string, docs []site.Document, source string) (Manifest, error) {
	if err := os.MkdirAll(s.siteDir(siteID), 0o755); err != nil {
		return Manifest{}, err
	}
	docsPath := s.IndexPath(siteID)
	file, err := os.Create(docsPath)
	if err != nil {
		return Manifest{}, err
	}
	enc := json.NewEncoder(file)
	for _, doc := range docs {
		if err := enc.Encode(doc); err != nil {
			_ = file.Close()
			return Manifest{}, err
		}
	}
	if err := file.Close(); err != nil {
		return Manifest{}, err
	}
	manifest := Manifest{Site: siteID, BuiltAt: time.Now().UTC(), DocCount: len(docs), Source: source, DocsPath: docsPath, SchemaVersion: "1.0"}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return Manifest{}, err
	}
	if err := os.WriteFile(s.ManifestPath(siteID), data, 0o644); err != nil {
		return Manifest{}, err
	}
	return manifest, nil
}

func (s Store) ReadIndex(siteID string) ([]site.Document, Manifest, error) {
	manifestData, err := os.ReadFile(s.ManifestPath(siteID))
	if err != nil {
		return nil, Manifest{}, err
	}
	var manifest Manifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		return nil, Manifest{}, err
	}
	file, err := os.Open(s.IndexPath(siteID))
	if err != nil {
		return nil, Manifest{}, err
	}
	defer file.Close()
	var docs []site.Document
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var doc site.Document
		if err := json.Unmarshal(scanner.Bytes(), &doc); err != nil {
			return nil, Manifest{}, err
		}
		docs = append(docs, doc)
	}
	return docs, manifest, scanner.Err()
}

func DefaultRoot() string {
	if value := os.Getenv("WEBCLI_CACHE_DIR"); value != "" {
		return value
	}
	if dir, err := os.UserCacheDir(); err == nil {
		return filepath.Join(dir, "webcli")
	}
	return ".webcli-cache"
}
