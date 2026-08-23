package system

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

type componentManifest struct {
	Version    int               `json:"version"`
	Hash       string            `json:"hash"`
	Components map[string]string `json:"components"`
}

func loadComponentManifest(web fs.FS) (map[string]string, string, error) {
	var data []byte
	var err error
	for _, name := range []string{"ui/dist/component-manifest.json", "ui/component-manifest.json"} {
		data, err = fs.ReadFile(web, name)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, "", fmt.Errorf("component manifest is required: %w", err)
	}
	var manifest componentManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, "", fmt.Errorf("decode component manifest: %w", err)
	}
	if manifest.Version != 1 {
		return nil, "", fmt.Errorf("unsupported component manifest version %d", manifest.Version)
	}
	if len(manifest.Components) == 0 {
		return nil, "", errors.New("component manifest contains no components")
	}
	canonical := map[string]string{}
	folded := map[string]bool{}
	for key, source := range manifest.Components {
		if !strings.HasPrefix(key, "/") || strings.TrimSpace(source) == "" {
			return nil, "", fmt.Errorf("invalid component manifest entry %q", key)
		}
		lower := strings.ToLower(key)
		if folded[lower] {
			return nil, "", fmt.Errorf("component manifest contains case-conflicting key %q", key)
		}
		folded[lower] = true
		canonical[key] = source
	}
	payload, err := json.Marshal(canonical)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(payload)
	calculated := hex.EncodeToString(sum[:])
	if manifest.Hash == "" || !strings.EqualFold(manifest.Hash, calculated) {
		return nil, "", fmt.Errorf("component manifest hash mismatch: got %q, want %q", manifest.Hash, calculated)
	}
	return canonical, calculated, nil
}
