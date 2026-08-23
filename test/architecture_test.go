package test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRootLayerDirectoriesExist(t *testing.T) {
	for _, directory := range []string{"config", "global", "model", "controller", "logic", "service", "routes", "middleware", "public", "migration", "example"} {
		info, err := os.Stat(filepath.Join("..", directory))
		if err != nil || !info.IsDir() {
			t.Fatalf("required root layer %q is missing", directory)
		}
	}
}

func TestLegacyInternalAdminIsRemoved(t *testing.T) {
	legacy := filepath.Join("..", "internal", "admin")
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("legacy implementation directory %q must not remain after root-layer migration", legacy)
	}
}
