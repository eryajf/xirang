package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.test/xirang\n\ngo 1.27.5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestModuleInitDryRunDoesNotWriteFiles(t *testing.T) {
	root := testProject(t)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"module", "init", "asset-center", "--dry-run"}, &stdout, &stderr, root); code != 0 {
		t.Fatalf("run returned %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "routes/asset-center/register.go") {
		t.Fatalf("dry run did not list route registration: %s", stdout.String())
	}
	if _, err := os.Stat(filepath.Join(root, "routes", "asset-center", "register.go")); !os.IsNotExist(err) {
		t.Fatalf("dry run wrote a file: %v", err)
	}
}

func TestModuleInitWritesExplicitAdapter(t *testing.T) {
	root := testProject(t)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"module", "init", "asset-center"}, &stdout, &stderr, root); code != 0 {
		t.Fatalf("run returned %d: %s", code, stderr.String())
	}
	adapter, err := os.ReadFile(filepath.Join(root, "modules", "asset-center.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(adapter), "example.test/xirang/routes/asset-center") {
		t.Fatalf("adapter did not import the generated route package: %s", adapter)
	}
	handler, err := os.ReadFile(filepath.Join(root, "controller", "asset-center", "handlers.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(handler), "public/tools") || !strings.Contains(string(handler), "common.RequestDB") {
		t.Fatalf("generated handler did not wire RequestDB and tools.OK: %s", handler)
	}
	routesFile, err := os.ReadFile(filepath.Join(root, "routes", "asset-center", "register.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(routesFile), "registrar.DB()") || !strings.Contains(string(routesFile), "Migrate:") {
		t.Fatalf("generated routes file did not expose Migrate and registrar.DB(): %s", routesFile)
	}
	page := filepath.Join(root, "ui", "src", "views", "asset-center", "index.vue")
	if _, err := os.Stat(page); err != nil {
		t.Fatalf("generated Vue page missing: %v", err)
	}
}

func TestModuleInitRejectsUnsafeOrExistingPaths(t *testing.T) {
	root := testProject(t)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"module", "init", "../escape"}, &stdout, &stderr, root); code != 2 {
		t.Fatalf("unsafe name returned %d, want 2", code)
	}
	if err := os.MkdirAll(filepath.Join(root, "routes", "asset"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "routes", "asset", "register.go")
	if err := os.WriteFile(path, []byte("preserve"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"module", "init", "asset"}, &stdout, &stderr, root); code != 1 {
		t.Fatalf("existing file returned %d, want 1", code)
	}
	contents, err := os.ReadFile(path)
	if err != nil || string(contents) != "preserve" {
		t.Fatalf("existing file was changed: %q, %v", contents, err)
	}
}
