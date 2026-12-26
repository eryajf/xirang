BINARY_NAME := xirang
OUTPUT_DIR := bin
UI_DIR := ui
LDFLAGS := -s -w

.PHONY: help ui-install ui-manifest ui-check-data ui-check ui-build test test-e2e test-mysql build build-linux dev preview preview-core docker-build clean

help:
	@echo "XiRang development targets"
	@echo "  ui-install   Install frontend dependencies"
	@echo "  ui-check     Check routes and demo data, build UI, lint and run unit tests"
	@echo "  ui-build     Build Art Design Pro into ui/dist"
	@echo "  test         Run Go vet/race tests and frontend checks"
	@echo "  test-e2e     Run Playwright smoke tests (starts preview when needed)"
	@echo "  test-mysql   Run migrations against XIRANG_TEST_MYSQL_DSN"
	@echo "  build        Build frontend and the embedded Go binary"
	@echo "  dev          Run the Go development server only"
	@echo "  preview      Run backend and frontend, opening the browser"
	@echo "  preview-core Run preview with reference/demo menus hidden"
	@echo "  docker-build Build the production-safe container image"

ui-install:
	pnpm --dir $(UI_DIR) install --frozen-lockfile

ui-manifest:
	pnpm --dir $(UI_DIR) routes:manifest

# Check the committed manifest before prebuild regenerates it.
ui-check-data:
	pnpm --dir $(UI_DIR) routes:check
	pnpm --dir $(UI_DIR) navigation:check
	pnpm --dir $(UI_DIR) demo-data:check

ui-check: ui-check-data ui-build
	pnpm --dir $(UI_DIR) lint
	pnpm --dir $(UI_DIR) test:unit

ui-build:
	pnpm --dir $(UI_DIR) build

test: ui-check
	go vet ./...
	go test -race ./...

test-e2e:
	pnpm --dir $(UI_DIR) test:e2e

test-mysql:
	@test -n "$(XIRANG_TEST_MYSQL_DSN)" || (echo "XIRANG_TEST_MYSQL_DSN is required" && exit 1)
	XIRANG_TEST_MYSQL_DSN="$(XIRANG_TEST_MYSQL_DSN)" go test ./controller/system -run TestMySQLMigrationsAndSeed -count=1

build: ui-build
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY_NAME) ./main.go

build-linux: ui-build
	mkdir -p $(OUTPUT_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o $(OUTPUT_DIR)/$(BINARY_NAME)-linux-amd64 ./main.go

dev: ui-manifest
	go run ./main.go

preview: ui-manifest
	@exec /bin/sh ./scripts/preview.sh

preview-core: ui-manifest
	@exec env ENABLE_REFERENCE_MENUS=false /bin/sh ./scripts/preview.sh

docker-build:
	docker build -t xirang:local .

clean:
	rm -rf $(OUTPUT_DIR) $(BINARY_NAME)
	find $(UI_DIR)/dist -mindepth 1 ! -name .gitkeep -delete
