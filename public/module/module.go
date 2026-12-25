// Package module defines the explicit, compile-time extension contract for
// XiRang business modules. It intentionally does not discover or load code at
// runtime: applications only register modules included in their Go build.
package module

import (
	"fmt"
	"strings"

	"github.com/eryajf/xirang/public/common"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Registrar is implemented by the application route host. Modules can only
// add routes through the same metadata-backed path used by the core modules,
// and read the configured database handle for request-scoped queries.
type Registrar interface {
	Register(common.RouteMeta, gin.HandlerFunc)
	DB() *gorm.DB
}

// Definition is the complete public contribution of one business module.
// Name is a stable lower-kebab identifier, not a display label. Migrate is
// optional and runs once during startup after core migrations succeed.
type Definition struct {
	Name     string
	Migrate  func(*gorm.DB) error
	Register func(Registrar)
}

// ValidateName accepts a stable lower-kebab identifier suitable for directory
// names, generated route prefixes, and permission-code prefixes.
func ValidateName(name string) error {
	if name == "" {
		return fmt.Errorf("module name is required")
	}
	if len(name) > 48 {
		return fmt.Errorf("module name must be at most 48 characters")
	}
	if name[0] < 'a' || name[0] > 'z' {
		return fmt.Errorf("module name must start with a lowercase letter")
	}
	if strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") || strings.Contains(name, "--") {
		return fmt.Errorf("module name must use single hyphens between words")
	}
	for _, character := range name {
		if (character >= 'a' && character <= 'z') || (character >= '0' && character <= '9') || character == '-' {
			continue
		}
		return fmt.Errorf("module name may contain only lowercase letters, digits, and hyphens")
	}
	return nil
}

// ValidateDefinition rejects incomplete module registrations before the
// application begins accepting requests.
func ValidateDefinition(definition Definition) error {
	if err := ValidateName(definition.Name); err != nil {
		return err
	}
	if definition.Register == nil {
		return fmt.Errorf("module %q has no route registration function", definition.Name)
	}
	return nil
}
