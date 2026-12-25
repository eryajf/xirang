// Command xirang contains source-owned developer utilities for this repository.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/eryajf/xirang/public/module"
)

type generatedFile struct {
	path    string
	content string
}

func main() {
	if code := run(os.Args[1:], os.Stdout, os.Stderr, mustGetwd()); code != 0 {
		os.Exit(code)
	}
}

func mustGetwd() string {
	directory, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return directory
}

func run(arguments []string, stdout, stderr io.Writer, workingDirectory string) int {
	if len(arguments) != 3 && len(arguments) != 4 || len(arguments) == 0 || arguments[0] != "module" || arguments[1] != "init" {
		printUsage(stderr)
		return 2
	}
	name := ""
	dryRun := false
	for _, argument := range arguments[2:] {
		switch argument {
		case "--dry-run":
			if dryRun {
				fmt.Fprintln(stderr, "--dry-run may be supplied once")
				return 2
			}
			dryRun = true
		default:
			if name != "" {
				printUsage(stderr)
				return 2
			}
			name = argument
		}
	}
	if err := module.ValidateName(name); err != nil {
		fmt.Fprintf(stderr, "invalid module name: %v\n", err)
		return 2
	}
	if isReservedName(name) {
		fmt.Fprintf(stderr, "invalid module name: %q is reserved by the XiRang core\n", name)
		return 2
	}
	root, err := findProjectRoot(workingDirectory)
	if err != nil {
		fmt.Fprintf(stderr, "cannot find XiRang project root: %v\n", err)
		return 1
	}
	modulePath, err := readModulePath(filepath.Join(root, "go.mod"))
	if err != nil {
		fmt.Fprintf(stderr, "cannot read Go module path: %v\n", err)
		return 1
	}
	files := renderModuleFiles(name, modulePath)
	for _, file := range files {
		if err := ensureWithinRoot(root, file.path); err != nil {
			fmt.Fprintf(stderr, "invalid generated path: %v\n", err)
			return 1
		}
		if _, err := os.Stat(filepath.Join(root, file.path)); err == nil {
			fmt.Fprintf(stderr, "refusing to overwrite existing file: %s\n", file.path)
			return 1
		} else if !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(stderr, "cannot inspect %s: %v\n", file.path, err)
			return 1
		}
	}
	if dryRun {
		for _, file := range files {
			fmt.Fprintln(stdout, file.path)
		}
		return 0
	}
	for _, file := range files {
		destination := filepath.Join(root, file.path)
		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			fmt.Fprintf(stderr, "cannot create directory for %s: %v\n", file.path, err)
			return 1
		}
		if err := os.WriteFile(destination, []byte(file.content), 0o644); err != nil {
			fmt.Fprintf(stderr, "cannot write %s: %v\n", file.path, err)
			return 1
		}
		fmt.Fprintln(stdout, file.path)
	}
	fmt.Fprintf(stdout, "\nModule %q was generated. Next: run pnpm --dir ui routes:manifest, then add its menu and approve its discovered API resource.\n", name)
	return 0
}

func printUsage(output io.Writer) {
	fmt.Fprintln(output, "usage: xirang module init <lower-kebab-name> [--dry-run]")
}

func findProjectRoot(start string) (string, error) {
	directory, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if info, statErr := os.Stat(filepath.Join(directory, "go.mod")); statErr == nil && !info.IsDir() {
			return directory, nil
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", errors.New("go.mod not found")
		}
		directory = parent
	}
}

func readModulePath(goModPath string) (string, error) {
	contents, err := os.ReadFile(goModPath)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(contents), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "module" {
			return fields[1], nil
		}
	}
	return "", errors.New("module declaration not found")
}

func ensureWithinRoot(root, relativePath string) error {
	if filepath.IsAbs(relativePath) {
		return errors.New("path must be relative")
	}
	destination := filepath.Join(root, relativePath)
	relative, err := filepath.Rel(root, destination)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return errors.New("path escapes project root")
	}
	return nil
}

func isReservedName(name string) bool {
	_, reserved := map[string]struct{}{
		"auth": {}, "system": {}, "public": {}, "routes": {}, "modules": {}, "ui": {},
	}[name]
	return reserved
}

func goPackageName(name string) string { return strings.ReplaceAll(name, "-", "_") }

func title(name string) string {
	words := strings.Split(name, "-")
	for index, word := range words {
		words[index] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(words, " ")
}

func renderModuleFiles(name, modulePath string) []generatedFile {
	packageName := goPackageName(name)
	displayName := title(name)
	codePrefix := strings.ReplaceAll(name, "-", ".")
	return []generatedFile{
		{path: filepath.Join("model", name, "entities.go"), content: fmt.Sprintf("// Package %s owns persisted entities for the %s business module.\npackage %s\n", packageName, displayName, packageName)},
		{path: filepath.Join("controller", name, "handlers.go"), content: fmt.Sprintf(`package %s

import (
	"%s/public/common"
	"%s/public/tools"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const healthCode = %q

type Controller struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Controller { return &Controller{db: db} }

// Handlers returns every HTTP handler exposed by this module.
func (ctrl *Controller) Handlers() map[string]gin.HandlerFunc {
	return map[string]gin.HandlerFunc{healthCode: ctrl.health}
}

func (ctrl *Controller) health(c *gin.Context) {
	_ = common.RequestDB(c, ctrl.db)
	tools.OK(c, gin.H{"module": %q})
}
`, packageName, modulePath, modulePath, codePrefix+".health", name)},
		{path: filepath.Join("routes", name, "register.go"), content: fmt.Sprintf(`// Package %s declares code-owned routes for the %s module.
package %s

import (
	"net/http"

	featurecontroller %q
	"%s/public/common"
	"%s/public/module"
	"gorm.io/gorm"
)

// Definition contributes every %s migration and route through XiRang's audited registrar.
func Definition() module.Definition {
	return module.Definition{
		Name: %q,
		Migrate: func(db *gorm.DB) error {
			// Add idempotent schema migrations for this module here.
			return nil
		},
		Register: func(registrar module.Registrar) {
			handlers := featurecontroller.New(registrar.DB()).Handlers()
			registrar.Register(common.RouteMeta{
				Method: http.MethodGet, Path: %q, Code: %q, Name: %q,
				Group: %q, Description: "Generated module health endpoint", AccessType: common.AccessPermissioned,
			}, handlers[%q])
		},
	}
}
`, packageName, displayName, packageName, modulePath+"/controller/"+name, modulePath, modulePath, displayName, name, "/api/v1/"+name+"/health", codePrefix+".health", "Read "+displayName+" module status", displayName, codePrefix+".health")},
		{path: filepath.Join("modules", name+".go"), content: fmt.Sprintf(`// Code generated by "xirang module init %s"; edit this source when the module changes.
package modules

import feature %q

func init() { Register(feature.Definition()) }
`, name, modulePath+"/routes/"+name)},
		{path: filepath.Join("controller", name, "handlers_test.go"), content: fmt.Sprintf(`package %s

import "testing"

func TestHandlersExposeHealth(t *testing.T) {
	if New(nil).Handlers()[healthCode] == nil {
		t.Fatalf("missing handler %%q", healthCode)
	}
}
`, packageName)},
		{path: filepath.Join("ui", "src", "views", name, "index.vue"), content: fmt.Sprintf(`<script setup lang="ts">
  import SystemPageHeader from '@/components/business/system-page-header/index.vue'

  defineOptions({ name: %q })
  const title = %q
</script>

<template>
  <div class="system-management-page">
    <SystemPageHeader :title="title" description="在此实现 %s 模块的业务功能。" />
    <ElCard class="system-table-card" shadow="never">
      <p>Replace this generated page with the %s business workflow.</p>
    </ElCard>
  </div>
</template>
`, strings.ReplaceAll(displayName, " ", ""), displayName, displayName, displayName)},
	}
}
