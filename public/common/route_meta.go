package common

const (
	AccessPublic        = "PUBLIC"
	AccessAuthenticated = "AUTHENTICATED"
	AccessPermissioned  = "PERMISSIONED"
	AccessInternal      = "INTERNAL"
)

// RouteMeta is the code-owned source of truth for API discovery and permission
// synchronization. It is intentionally shared without importing HTTP layers.
type RouteMeta struct {
	Method, Path, Code, Name, Group, Description, AccessType, Handler string
}
