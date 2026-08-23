package config

import "testing"

func TestReleaseRejectsDevelopmentCredentials(t *testing.T) {
	t.Setenv("SYSTEM_MODE", "release")
	t.Setenv("JWT_KEY", "development-only-change-this-key-32b")
	t.Setenv("INITIAL_ADMIN_PASSWORD", "Admin@123456")
	t.Setenv("COOKIE_SECURE", "true")
	if _, err := Load(); err == nil {
		t.Fatal("release configuration accepted development credentials")
	}
}

func TestReferenceMenusAndTrustedProxiesAreConfigured(t *testing.T) {
	t.Setenv("SYSTEM_MODE", "debug")
	t.Setenv("ENABLE_REFERENCE_MENUS", "false")
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8, 127.0.0.1")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ReferenceMenus || len(cfg.TrustedProxies) != 2 {
		t.Fatalf("referenceMenus=%v trustedProxies=%v", cfg.ReferenceMenus, cfg.TrustedProxies)
	}
}
