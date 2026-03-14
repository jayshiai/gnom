package output

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func ReadManifest(gnomDir string) (*Manifest, error) {
	path := filepath.Join(gnomDir, ManifestFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}

	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}

	return &m, nil
}

func ReadGraph(gnomDir string) (*GraphJSON, error) {
	path := filepath.Join(gnomDir, GraphFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read graph: %w", err)
	}

	var g GraphJSON
	if err := json.Unmarshal(data, &g); err != nil {
		return nil, fmt.Errorf("parse graph: %w", err)
	}

	return &g, nil
}

func ReadEnrichment(gnomDir, nodeID string) (*EnrichmentFile, error) {
	path := filepath.Join(gnomDir, EnrichmentsDir, nodeID+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read enrichment: %w", err)
	}

	var e EnrichmentFile
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, fmt.Errorf("parse enrichment: %w", err)
	}

	return &e, nil
}

func ReadAllEnrichments(gnomDir string) (map[string]*EnrichmentFile, error) {
	dir := filepath.Join(gnomDir, EnrichmentsDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read enrichments dir: %w", err)
	}

	result := make(map[string]*EnrichmentFile)
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		nodeID := entry.Name()[:len(entry.Name())-5]
		e, err := ReadEnrichment(gnomDir, nodeID)
		if err != nil {
			continue
		}
		result[nodeID] = e
	}

	return result, nil
}
