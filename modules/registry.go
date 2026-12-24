// Package modules is the application-owned compile-time registry for optional
// business modules. Generated adapter files call Register from init; importing
// source dynamically or scanning the filesystem is deliberately unsupported.
package modules

import (
	"fmt"
	"sort"
	"sync"

	"github.com/eryajf/xirang/public/module"
)

var registry = struct {
	sync.RWMutex
	definitions map[string]module.Definition
}{definitions: make(map[string]module.Definition)}

// Register adds a definition linked into the current binary. Invalid or
// duplicate modules are programming errors and must prevent an unsafe startup.
func Register(definition module.Definition) {
	if err := module.ValidateDefinition(definition); err != nil {
		panic(fmt.Sprintf("invalid XiRang module: %v", err))
	}
	registry.Lock()
	defer registry.Unlock()
	if _, exists := registry.definitions[definition.Name]; exists {
		panic(fmt.Sprintf("duplicate XiRang module %q", definition.Name))
	}
	registry.definitions[definition.Name] = definition
}

// RegisterAll contributes every compiled module in stable name order.
func RegisterAll(registrar module.Registrar) {
	registry.RLock()
	definitions := make([]module.Definition, 0, len(registry.definitions))
	for _, definition := range registry.definitions {
		definitions = append(definitions, definition)
	}
	registry.RUnlock()
	sort.Slice(definitions, func(left, right int) bool { return definitions[left].Name < definitions[right].Name })
	for _, definition := range definitions {
		definition.Register(registrar)
	}
}

// Names returns the compiled module identifiers in stable order. It is useful
// for startup diagnostics and registry tests without exposing mutable state.
func Names() []string {
	registry.RLock()
	names := make([]string, 0, len(registry.definitions))
	for name := range registry.definitions {
		names = append(names, name)
	}
	registry.RUnlock()
	sort.Strings(names)
	return names
}
