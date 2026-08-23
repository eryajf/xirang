package system

import (
	"strings"

	"gorm.io/gorm"
)

// authorizationSnapshot is an immutable, process-local view of active API grants.
// Relationship tables remain the source of truth; requests only read this snapshot.
type authorizationSnapshot struct {
	allowed map[uint]map[string]struct{}
}

func authorizationKey(method, path string) string {
	return strings.ToUpper(method) + " " + normalizePath(path)
}

func (snapshot *authorizationSnapshot) allows(userID uint, method, path string) bool {
	if snapshot == nil {
		return false
	}
	_, ok := snapshot.allowed[userID][authorizationKey(method, path)]
	return ok
}

func (a *App) buildAuthorizationSnapshot(db *gorm.DB) (*authorizationSnapshot, error) {
	type grant struct {
		UserID uint
		Method string
		Path   string
	}
	var grants []grant
	err := db.Table("user_roles").
		Select("user_roles.user_id, api_resources.method, api_resources.path").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Joins("JOIN role_api_resources ON role_api_resources.role_id = user_roles.role_id").
		Joins("JOIN api_resources ON api_resources.id = role_api_resources.api_resource_id").
		Where("roles.status = ? AND api_resources.access_type = ? AND api_resources.lifecycle = ?", "ENABLED", AccessPermissioned, "ACTIVE").
		Scan(&grants).Error
	if err != nil {
		return nil, err
	}
	result := &authorizationSnapshot{allowed: make(map[uint]map[string]struct{})}
	for _, grant := range grants {
		if result.allowed[grant.UserID] == nil {
			result.allowed[grant.UserID] = make(map[string]struct{})
		}
		result.allowed[grant.UserID][authorizationKey(grant.Method, grant.Path)] = struct{}{}
	}
	return result, nil
}

func affectsAuthorizationSnapshot(code string) bool {
	return strings.HasPrefix(code, "user.") ||
		strings.HasPrefix(code, "role.") ||
		strings.HasPrefix(code, "api.") ||
		code == "auth.register"
}
