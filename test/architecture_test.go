package test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRootLayerDirectoriesExist(t *testing.T) {
	for _, directory := range []string{"cmd", "config", "global", "model", "controller", "routes", "middleware", "modules", "public", "migration"} {
		info, err := os.Stat(filepath.Join("..", directory))
		if err != nil || !info.IsDir() {
			t.Fatalf("required root layer %q is missing", directory)
		}
	}
}

func TestAdminUsesRootLayers(t *testing.T) {
	dir := filepath.Join("..", "internal", "admin")
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("admin code belongs in the root layers, unexpected directory %q", dir)
	}
}
