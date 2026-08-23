package system

import "testing"

func TestPasswordHashRoundTrip(t *testing.T) {
	hash, err := hashPassword("CorrectHorseBattery1!")
	if err != nil {
		t.Fatalf("hashPassword() error = %v", err)
	}
	if !verifyPassword(hash, "CorrectHorseBattery1!") {
		t.Fatal("verifyPassword() rejected the original password")
	}
	if verifyPassword(hash, "IncorrectHorseBattery1!") {
		t.Fatal("verifyPassword() accepted an incorrect password")
	}
}

func TestPasswordLengthValidation(t *testing.T) {
	if _, err := hashPassword("short"); err == nil {
		t.Fatal("hashPassword() accepted a short password")
	}
}

func TestNormalizePathAndRouteFingerprint(t *testing.T) {
	if got := normalizePath("api/v1/users/"); got != "/api/v1/users" {
		t.Fatalf("normalizePath() = %q", got)
	}
	a := RouteMeta{Method: "GET", Path: "/api/v1/users", Code: "user.list", AccessType: AccessPermissioned}
	b := a
	if routeFingerprint(a) != routeFingerprint(b) {
		t.Fatal("equal route metadata produced different fingerprints")
	}
	b.Method = "POST"
	if routeFingerprint(a) == routeFingerprint(b) {
		t.Fatal("different route metadata produced the same fingerprint")
	}
}

func TestValidateBrandURL(t *testing.T) {
	valid := []string{"", "/uploads/branding/logo.png", "https://cdn.example.com/logo.webp"}
	for _, value := range valid {
		if err := validateBrandURL(value); err != nil {
			t.Errorf("validateBrandURL(%q) error = %v", value, err)
		}
	}
	invalid := []string{"http://example.com/logo.png", "javascript:alert(1)", "/other/logo.png"}
	for _, value := range invalid {
		if err := validateBrandURL(value); err == nil {
			t.Errorf("validateBrandURL(%q) unexpectedly succeeded", value)
		}
	}
}
