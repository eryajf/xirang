// Package config contains deployment-level configuration. It deliberately does
// not contain mutable platform settings; those belong to system_settings.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Mode            string
	Port            int
	DatabaseDriver  string
	DatabaseSource  string
	JWTSecret       string
	Issuer          string
	Audience        string
	AdminPassword   string
	UploadDir       string
	BusinessFileDir string
	SecureCookies   bool
	AllowedOrigins  []string
	TrustedProxies  []string
	ReferenceMenus      bool
	DemoData            bool
	ExposeMetrics       bool
	ExposeOpenAPI       bool
	AuditReadOperations bool
}

func Load() (Config, error) {
	port, err := strconv.Atoi(env("SYSTEM_PORT", "8888"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid SYSTEM_PORT: %w", err)
	}
	cfg := Config{
		Mode: env("SYSTEM_MODE", "debug"), Port: port,
		DatabaseDriver: env("DATABASE_DRIVER", "sqlite3"),
		DatabaseSource: env("DATABASE_SOURCE", "data/xirang-v1.db"),
		JWTSecret:      env("JWT_KEY", "development-only-change-this-key-32b"),
		Issuer:         env("JWT_ISSUER", "xirang"), Audience: env("JWT_AUDIENCE", "xirang-admin"),
		AdminPassword:       env("INITIAL_ADMIN_PASSWORD", "Admin@123456"),
		UploadDir:           env("UPLOAD_DIR", "data/uploads/branding"),
		BusinessFileDir:     env("BUSINESS_FILE_DIR", "data/uploads/files"),
		SecureCookies:       envBool("COOKIE_SECURE", false),
		ReferenceMenus:      envBool("ENABLE_REFERENCE_MENUS", true),
		DemoData:            envBool("ENABLE_DEMO_DATA", env("SYSTEM_MODE", "debug") != "release"),
		ExposeMetrics:       envBool("EXPOSE_METRICS", env("SYSTEM_MODE", "debug") != "release"),
		ExposeOpenAPI:       envBool("EXPOSE_OPENAPI", env("SYSTEM_MODE", "debug") != "release"),
		AuditReadOperations: envBool("AUDIT_READ_OPERATIONS", false),
	}
	for _, origin := range strings.Split(env("ALLOWED_ORIGINS", "http://localhost:3006,http://127.0.0.1:3006,http://localhost:5173,http://127.0.0.1:5173"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			cfg.AllowedOrigins = append(cfg.AllowedOrigins, origin)
		}
	}
	for _, proxy := range strings.Split(env("TRUSTED_PROXIES", ""), ",") {
		if proxy = strings.TrimSpace(proxy); proxy != "" {
			cfg.TrustedProxies = append(cfg.TrustedProxies, proxy)
		}
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, fmt.Errorf("JWT_KEY must contain at least 32 bytes")
	}
	if len(cfg.AdminPassword) < 12 || len(cfg.AdminPassword) > 128 {
		return Config{}, fmt.Errorf("INITIAL_ADMIN_PASSWORD must contain 12 to 128 characters")
	}
	if cfg.Mode == "release" && (cfg.JWTSecret == "development-only-change-this-key-32b" || cfg.AdminPassword == "Admin@123456") {
		return Config{}, fmt.Errorf("production requires explicit JWT_KEY and INITIAL_ADMIN_PASSWORD")
	}
	if cfg.Mode == "release" && !cfg.SecureCookies {
		return Config{}, fmt.Errorf("production requires COOKIE_SECURE=true")
	}
	return cfg, nil
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func envBool(name string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}
