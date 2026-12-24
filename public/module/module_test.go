package module

import "testing"

func TestValidateName(t *testing.T) {
	for _, name := range []string{"asset", "asset-center", "v2-report"} {
		if err := ValidateName(name); err != nil {
			t.Fatalf("ValidateName(%q) returned %v", name, err)
		}
	}
	for _, name := range []string{"", "Asset", "asset_1", "asset--center", "asset-", "../asset"} {
		if err := ValidateName(name); err == nil {
			t.Fatalf("ValidateName(%q) succeeded", name)
		}
	}
}

func TestValidateDefinition(t *testing.T) {
	if err := ValidateDefinition(Definition{Name: "asset"}); err == nil {
		t.Fatal("definition without Register must fail")
	}
	if err := ValidateDefinition(Definition{Name: "asset", Register: func(Registrar) {}}); err != nil {
		t.Fatalf("valid definition returned %v", err)
	}
}
