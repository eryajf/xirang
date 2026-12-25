package system

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/eryajf/xirang/public/authz"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type userInput struct {
	Nickname     string  `json:"nickname"`
	DisplayName  string  `json:"displayName"`
	Password     string  `json:"password"`
	Email        string  `json:"email"`
	Phone        string  `json:"phone"`
	Avatar       string  `json:"avatar"`
	DepartmentID *uint   `json:"departmentId"`
	Status       string  `json:"status"`
	RoleIDs      *[]uint `json:"roleIds"`
}

func (a *App) listUsers(c *gin.Context) {
	current, size := pagination(c)
	query := a.dbFor(c).Model(&User{})
	identity, _ := currentIdentity(c)
	roleScopes := make([]string, 0, len(identity.Roles))
	for _, role := range identity.Roles {
		roleScopes = append(roleScopes, role.DataScope)
	}
	query, err := authz.Apply(query, authz.Subject{UserID: identity.User.ID, DepartmentID: identity.User.DepartmentID, IsSuper: identity.IsSuper, RoleScopes: roleScopes}, "users.department_id", "users.id")
	if err != nil {
		fail(c, 500, "DATA_SCOPE_FAILED", "apply data scope failed")
		return
	}
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("username LIKE ? OR nickname LIKE ? OR email LIKE ?", like, like, like)
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if dept := strings.TrimSpace(c.Query("departmentId")); dept != "" {
		if deptID, parseErr := strconv.ParseUint(dept, 10, 64); parseErr == nil && deptID > 0 {
			query = query.Where("department_id = ?", uint(deptID))
		} else {
			query = query.Where("1 = 0")
		}
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		fail(c, 500, "INTERNAL", "query users failed")
		return
	}
	var users []User
	if err := query.Preload("Roles").Preload("Department").Order("id DESC").Offset((current - 1) * size).Limit(size).Find(&users).Error; err != nil {
		fail(c, 500, "INTERNAL", "query users failed")
		return
	}
	records := make([]gin.H, 0, len(users))
	for i := range users {
		records = append(records, a.userDTO(c, users[i]))
	}
	ok(c, page{Records: records, Current: current, Size: size, Total: total})
}

func (a *App) createUser(c *gin.Context) {
	var raw struct {
		Username string `json:"username"`
		UserName string `json:"userName"`
		userInput
	}
	if !bind(c, &raw) {
		return
	}
	if raw.Username == "" {
		raw.Username = raw.UserName
	}
	if raw.RoleIDs != nil && !a.allowInlineRoleAssignment(c, *raw.RoleIDs) {
		return
	}
	if !a.allowDepartmentMutation(c, raw.DepartmentID, nil, true) {
		return
	}
	username := strings.ToLower(strings.TrimSpace(raw.Username))
	if len(username) < 3 || len(username) > 64 {
		fail(c, 400, "INVALID_USERNAME", "username must contain 3 to 64 characters")
		return
	}
	hash, err := hashPassword(raw.Password)
	if err != nil {
		fail(c, 400, "INVALID_PASSWORD", err.Error())
		return
	}
	status := normalizeStatus(raw.Status)
	if status == "" {
		fail(c, 400, "INVALID_STATUS", "status must be ENABLED or DISABLED")
		return
	}
	displayName := strings.TrimSpace(raw.Nickname)
	if displayName == "" {
		displayName = strings.TrimSpace(raw.DisplayName)
	}
	if displayName == "" {
		displayName = username
	}
	user := User{Username: username, Nickname: displayName, PasswordHash: hash, Email: strings.TrimSpace(raw.Email), Phone: strings.TrimSpace(raw.Phone), Avatar: strings.TrimSpace(raw.Avatar), DepartmentID: raw.DepartmentID, Status: status, AuthVersion: 1}
	err = a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		if err := validateDepartment(tx, raw.DepartmentID); err != nil {
			return err
		}
		if raw.RoleIDs != nil {
			if err := validateRoles(tx, *raw.RoleIDs, false); err != nil {
				return err
			}
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		if raw.RoleIDs != nil {
			for _, roleID := range uniqueIDs(*raw.RoleIDs) {
				if err := tx.Create(&UserRole{UserID: user.ID, RoleID: roleID}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		conflictOrBad(c, err)
		return
	}
	if err := a.dbFor(c).Preload("Roles").Preload("Department").First(&user, user.ID).Error; err != nil {
		fail(c, 500, "INTERNAL", "reload created user failed")
		return
	}
	created(c, a.userDTO(c, user))
}

func (a *App) getUser(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var user User
	query, inScope := a.userScopeQuery(c, id)
	if !inScope {
		return
	}
	if err := query.Preload("Roles").Preload("Department").First(&user, id).Error; err != nil {
		notFoundOrInternal(c, err, "user")
		return
	}
	ok(c, a.userDTO(c, user))
}

func (a *App) userDTO(c *gin.Context, user User) gin.H {
	roleIDs := make([]uint, 0, len(user.Roles))
	roleNames := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		roleIDs = append(roleIDs, role.ID)
		roleNames = append(roleNames, role.Name)
	}
	departmentName := ""
	if user.Department != nil {
		departmentName = user.Department.Name
	}
	return gin.H{"id": user.ID, "userId": user.ID, "username": user.Username, "userName": user.Username, "nickname": user.Nickname, "displayName": user.Nickname, "email": user.Email, "phone": user.Phone, "avatar": user.Avatar, "departmentId": user.DepartmentID, "departmentName": departmentName, "status": user.Status, "roleIds": roleIDs, "roleNames": roleNames, "roles": user.Roles, "createdAt": user.CreatedAt, "updatedAt": user.UpdatedAt}
}

func (a *App) updateUser(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	if !a.allowProtectedUserMutation(c, id) {
		return
	}
	if _, ok := a.userScopeQuery(c, id); !ok {
		return
	}
	var input userInput
	if !bind(c, &input) {
		return
	}
	if input.Nickname == "" {
		input.Nickname = input.DisplayName
	}
	if strings.TrimSpace(input.Nickname) == "" {
		fail(c, 400, "INVALID_DISPLAY_NAME", "displayName is required")
		return
	}
	status := normalizeStatus(input.Status)
	if status == "" {
		fail(c, 400, "INVALID_STATUS", "status must be ENABLED or DISABLED")
		return
	}
	var user User
	if err := a.dbFor(c).First(&user, id).Error; err != nil {
		notFoundOrInternal(c, err, "user")
		return
	}
	if !a.allowDepartmentMutation(c, input.DepartmentID, user.DepartmentID, false) {
		return
	}
	if user.Status == "ENABLED" && status == "DISABLED" {
		if err := a.ensureNotLastSuperUser(a.dbFor(c), user.ID, nil); err != nil {
			fail(c, 409, "LAST_SUPER_ADMIN_REQUIRED", err.Error())
			return
		}
	}
	if input.RoleIDs != nil {
		if !a.allowInlineRoleAssignment(c, *input.RoleIDs) {
			return
		}
		if err := a.ensureNotLastSuperUser(a.dbFor(c), user.ID, *input.RoleIDs); err != nil {
			fail(c, 409, "LAST_SUPER_ADMIN_REQUIRED", err.Error())
			return
		}
	}
	err := a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		if err := validateDepartment(tx, input.DepartmentID); err != nil {
			return err
		}
		updates := map[string]any{"nickname": strings.TrimSpace(input.Nickname), "email": strings.TrimSpace(input.Email), "phone": strings.TrimSpace(input.Phone), "avatar": strings.TrimSpace(input.Avatar), "department_id": input.DepartmentID, "status": status}
		if user.Status != status || input.RoleIDs != nil {
			updates["auth_version"] = gorm.Expr("auth_version + 1")
		}
		if err := tx.Model(&user).Updates(updates).Error; err != nil {
			return err
		}
		if input.RoleIDs != nil {
			if err := validateRoles(tx, *input.RoleIDs, false); err != nil {
				return err
			}
			if err := tx.Where("user_id = ?", id).Delete(&UserRole{}).Error; err != nil {
				return err
			}
			for _, roleID := range uniqueIDs(*input.RoleIDs) {
				if err := tx.Create(&UserRole{UserID: id, RoleID: roleID}).Error; err != nil {
					return err
				}
			}
		}
		if status == "DISABLED" {
			now := time.Now().UTC()
			return tx.Model(&RefreshSession{}).Where("user_id = ? AND revoked_at IS NULL", id).Update("revoked_at", now).Error
		}
		return nil
	})
	if err != nil {
		conflictOrBad(c, err)
		return
	}
	a.getUser(c)
}

func (a *App) deleteUser(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	if !a.allowProtectedUserMutation(c, id) {
		return
	}
	if _, ok := a.userScopeQuery(c, id); !ok {
		return
	}
	identity, _ := currentIdentity(c)
	if id == identity.User.ID {
		fail(c, 409, "SELF_DELETE", "cannot delete current user")
		return
	}
	if err := a.ensureNotLastSuperUser(a.dbFor(c), id, nil); err != nil {
		fail(c, 409, "LAST_SUPER_ADMIN_REQUIRED", err.Error())
		return
	}
	err := a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&SystemAsset{}).Where("uploaded_by = ?", id).Update("uploaded_by", nil).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&UserRole{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&RefreshSession{}).Error; err != nil {
			return err
		}
		result := tx.Delete(&User{}, id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
	if err != nil {
		notFoundOrInternal(c, err, "user")
		return
	}
	ok(c, gin.H{})
}

func (a *App) setUserStatus(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	if !a.allowProtectedUserMutation(c, id) {
		return
	}
	if _, ok := a.userScopeQuery(c, id); !ok {
		return
	}
	var input struct {
		Status string `json:"status" binding:"required"`
	}
	if !bind(c, &input) {
		return
	}
	status := normalizeStatus(input.Status)
	if status == "" {
		fail(c, 400, "INVALID_STATUS", "invalid status")
		return
	}
	if status == "DISABLED" {
		if err := a.ensureNotLastSuperUser(a.dbFor(c), id, nil); err != nil {
			fail(c, 409, "LAST_SUPER_ADMIN_REQUIRED", err.Error())
			return
		}
	}
	err := a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&User{}).Where("id = ?", id).Updates(map[string]any{"status": status, "auth_version": gorm.Expr("auth_version + 1")})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if status == "DISABLED" {
			now := time.Now().UTC()
			return tx.Model(&RefreshSession{}).Where("user_id = ? AND revoked_at IS NULL", id).Update("revoked_at", now).Error
		}
		return nil
	})
	if err != nil {
		notFoundOrInternal(c, err, "user")
		return
	}
	ok(c, gin.H{})
}

func (a *App) resetUserPassword(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	if !a.allowProtectedUserMutation(c, id) {
		return
	}
	if _, ok := a.userScopeQuery(c, id); !ok {
		return
	}
	var input struct {
		Password string `json:"password" binding:"required"`
	}
	if !bind(c, &input) {
		return
	}
	hash, err := hashPassword(input.Password)
	if err != nil {
		fail(c, 400, "INVALID_PASSWORD", err.Error())
		return
	}
	err = a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&User{}).Where("id = ?", id).Updates(map[string]any{"password_hash": hash, "auth_version": gorm.Expr("auth_version + 1")})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		now := timeNow()
		return tx.Model(&RefreshSession{}).Where("user_id = ? AND revoked_at IS NULL", id).Update("revoked_at", now).Error
	})
	if err != nil {
		notFoundOrInternal(c, err, "user")
		return
	}
	ok(c, gin.H{})
}

func (a *App) setUserRoles(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	if !a.allowProtectedUserMutation(c, id) {
		return
	}
	if _, ok := a.userScopeQuery(c, id); !ok {
		return
	}
	var input struct {
		RoleIDs []uint `json:"roleIds"`
	}
	if !bind(c, &input) {
		return
	}
	if !a.allowInlineRoleAssignment(c, input.RoleIDs) {
		return
	}
	identity, _ := currentIdentity(c)
	requested, err := includesSuperRole(a.dbFor(c), input.RoleIDs)
	if err != nil {
		fail(c, 500, "INTERNAL", "could not validate roles")
		return
	}
	currentlySuper, err := userHasSuperRole(a.dbFor(c), id)
	if err != nil {
		fail(c, 500, "INTERNAL", "could not validate current roles")
		return
	}
	if !identity.IsSuper && (requested || currentlySuper) {
		fail(c, 403, "SUPER_ROLE_FORBIDDEN", "only a super administrator may change super administrator membership")
		return
	}
	if err := a.ensureNotLastSuperUser(a.dbFor(c), id, input.RoleIDs); err != nil {
		fail(c, 409, "LAST_SUPER_ADMIN_REQUIRED", err.Error())
		return
	}
	err = a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		if err := validateRoles(tx, input.RoleIDs, false); err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&UserRole{}).Error; err != nil {
			return err
		}
		for _, rid := range uniqueIDs(input.RoleIDs) {
			if err := tx.Create(&UserRole{UserID: id, RoleID: rid}).Error; err != nil {
				return err
			}
		}
		result := tx.Model(&User{}).Where("id = ?", id).Update("auth_version", gorm.Expr("auth_version + 1"))
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return result.Error
	})
	if err != nil {
		conflictOrBad(c, err)
		return
	}
	ok(c, gin.H{})
}

func includesSuperRole(db *gorm.DB, roleIDs []uint) (bool, error) {
	if len(roleIDs) == 0 {
		return false, nil
	}
	var count int64
	err := db.Model(&Role{}).Where("id IN ? AND code = ?", uniqueIDs(roleIDs), "super_admin").Count(&count).Error
	return count > 0, err
}

func userHasSuperRole(db *gorm.DB, userID uint) (bool, error) {
	var count int64
	err := db.Table("user_roles").Joins("JOIN roles ON roles.id = user_roles.role_id").Where("user_roles.user_id = ? AND roles.code = ?", userID, "super_admin").Count(&count).Error
	return count > 0, err
}

func (a *App) allowProtectedUserMutation(c *gin.Context, userID uint) bool {
	identity, ok := currentIdentity(c)
	if !ok {
		fail(c, 401, "UNAUTHENTICATED", "authentication required")
		return false
	}
	targetIsSuper, err := userHasSuperRole(a.dbFor(c), userID)
	if err != nil {
		fail(c, 500, "INTERNAL", "could not validate protected user")
		return false
	}
	if targetIsSuper && !identity.IsSuper {
		fail(c, 403, "SUPER_USER_FORBIDDEN", "only a super administrator may modify a super administrator")
		return false
	}
	return true
}

// userScopeQuery applies the caller's effective data scope before loading a
// target user. Every user resource mutation must use this guard so that an ID
// cannot bypass the same scope used by the list endpoint.
func (a *App) userScopeQuery(c *gin.Context, userID uint) (*gorm.DB, bool) {
	identity, ok := currentIdentity(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
		return nil, false
	}
	if identity.IsSuper {
		return a.dbFor(c).Model(&User{}).Where("users.id = ?", userID), true
	}
	roleScopes := make([]string, 0, len(identity.Roles))
	for _, role := range identity.Roles {
		roleScopes = append(roleScopes, role.DataScope)
	}
	query, err := authz.Apply(a.dbFor(c).Model(&User{}), authz.Subject{
		UserID: identity.User.ID, DepartmentID: identity.User.DepartmentID,
		RoleScopes: roleScopes,
	}, "users.department_id", "users.id")
	if err != nil {
		fail(c, http.StatusInternalServerError, "DATA_SCOPE_FAILED", "apply data scope failed")
		return nil, false
	}
	var count int64
	if err := query.Where("users.id = ?", userID).Count(&count).Error; err != nil {
		fail(c, http.StatusInternalServerError, "INTERNAL", "query user scope failed")
		return nil, false
	}
	if count == 0 {
		fail(c, http.StatusNotFound, "NOT_FOUND", "user not found")
		return nil, false
	}
	return query.Where("users.id = ?", userID), true
}

func (a *App) allowInlineRoleAssignment(c *gin.Context, roleIDs []uint) bool {
	identity, ok := currentIdentity(c)
	if !ok {
		fail(c, 401, "UNAUTHENTICATED", "authentication required")
		return false
	}
	requestedSuper, err := includesSuperRole(a.dbFor(c), roleIDs)
	if err != nil {
		fail(c, 500, "INTERNAL", "could not validate roles")
		return false
	}
	if requestedSuper && !identity.IsSuper {
		fail(c, 403, "SUPER_ROLE_FORBIDDEN", "only a super administrator may assign the super administrator role")
		return false
	}
	if identity.IsSuper {
		return true
	}
	snapshot, _ := a.authorizationSnapshot.Load().(*authorizationSnapshot)
	if !snapshot.allows(identity.User.ID, http.MethodPut, "/api/v1/users/:id/roles") {
		fail(c, 403, "ROLE_ASSIGNMENT_FORBIDDEN", "user role assignment permission is required")
		return false
	}
	if !a.rolesWithinGrantBoundary(c, identity, roleIDs, snapshot) {
		fail(c, 403, "ROLE_ASSIGNMENT_ESCALATION", "cannot assign a role with broader permissions than your own")
		return false
	}
	return true
}

func (a *App) rolesWithinGrantBoundary(c *gin.Context, identity Identity, roleIDs []uint, snapshot *authorizationSnapshot) bool {
	if len(roleIDs) == 0 {
		return true
	}
	var roles []Role
	if err := a.dbFor(c).Where("id IN ? AND status = ? AND is_system = ?", uniqueIDs(roleIDs), "ENABLED", false).Find(&roles).Error; err != nil {
		return false
	}
	if len(roles) != len(uniqueIDs(roleIDs)) {
		return false
	}
	allowedScope := authz.EffectiveScope(identitySubject(identity))
	for _, role := range roles {
		if scopeRank(role.DataScope) > scopeRank(allowedScope) {
			return false
		}
		var grants []struct{ Method, Path string }
		if err := a.dbFor(c).Table("api_resources").Select("api_resources.method, api_resources.path").
			Joins("JOIN role_api_resources ON role_api_resources.api_resource_id = api_resources.id").
			Where("role_api_resources.role_id = ? AND api_resources.access_type = ? AND api_resources.lifecycle = ?", role.ID, AccessPermissioned, "ACTIVE").Find(&grants).Error; err != nil {
			return false
		}
		for _, grant := range grants {
			if !snapshot.allows(identity.User.ID, grant.Method, grant.Path) {
				return false
			}
		}
	}
	return true
}

func identitySubject(identity Identity) authz.Subject {
	scopes := make([]string, 0, len(identity.Roles))
	for _, role := range identity.Roles {
		scopes = append(scopes, role.DataScope)
	}
	return authz.Subject{UserID: identity.User.ID, DepartmentID: identity.User.DepartmentID, IsSuper: identity.IsSuper, RoleScopes: scopes}
}

func scopeRank(scope string) int {
	switch scope {
	case authz.ScopeAll:
		return 4
	case authz.ScopeDepartmentAndChildren:
		return 3
	case authz.ScopeDepartment:
		return 2
	default:
		return 1
	}
}

func (a *App) allowDepartmentMutation(c *gin.Context, targetDept, existingDept *uint, isCreate bool) bool {
	identity, ok := currentIdentity(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
		return false
	}
	if identity.IsSuper {
		return true
	}
	scope := authz.EffectiveScope(identitySubject(identity))
	switch scope {
	case authz.ScopeAll:
		return true
	case authz.ScopeSelf:
		if isCreate {
			fail(c, http.StatusForbidden, "DATA_SCOPE_FORBIDDEN", "data scope does not allow creating users")
			return false
		}
		if !sameUintPtr(targetDept, existingDept) {
			fail(c, http.StatusForbidden, "DATA_SCOPE_FORBIDDEN", "cannot move user outside your data scope")
			return false
		}
		return true
	case authz.ScopeDepartment:
		if identity.User.DepartmentID == nil || targetDept == nil || *targetDept != *identity.User.DepartmentID {
			fail(c, http.StatusForbidden, "DATA_SCOPE_FORBIDDEN", "target department is outside your data scope")
			return false
		}
		return true
	case authz.ScopeDepartmentAndChildren:
		if identity.User.DepartmentID == nil || targetDept == nil {
			fail(c, http.StatusForbidden, "DATA_SCOPE_FORBIDDEN", "target department is outside your data scope")
			return false
		}
		allowed, err := a.departmentWithinSubtree(a.dbFor(c), *identity.User.DepartmentID, *targetDept)
		if err != nil {
			fail(c, http.StatusInternalServerError, "DATA_SCOPE_FAILED", "verify department scope failed")
			return false
		}
		if !allowed {
			fail(c, http.StatusForbidden, "DATA_SCOPE_FORBIDDEN", "target department is outside your data scope")
			return false
		}
		return true
	default:
		fail(c, http.StatusForbidden, "DATA_SCOPE_FORBIDDEN", "target department is outside your data scope")
		return false
	}
}

func sameUintPtr(left, right *uint) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

func (a *App) departmentWithinSubtree(db *gorm.DB, rootID, targetID uint) (bool, error) {
	if rootID == targetID {
		return true, nil
	}
	visited := map[uint]bool{rootID: true}
	frontier := []uint{rootID}
	for len(frontier) > 0 {
		var children []uint
		if err := db.Model(&Department{}).Where("parent_id IN ?", frontier).Pluck("id", &children).Error; err != nil {
			return false, err
		}
		next := make([]uint, 0, len(children))
		for _, child := range children {
			if child == targetID {
				return true, nil
			}
			if !visited[child] {
				visited[child] = true
				next = append(next, child)
			}
		}
		frontier = next
	}
	return false, nil
}

func (a *App) ensureNotLastSuperUser(db *gorm.DB, userID uint, newRoleIDs []uint) error {
	var super Role
	if err := db.Where("code = ?", "super_admin").First(&super).Error; err != nil {
		return nil
	}
	var target User
	if err := db.First(&target, userID).Error; err != nil {
		return nil
	}
	var association int64
	db.Model(&UserRole{}).Where("user_id = ? AND role_id = ?", userID, super.ID).Count(&association)
	if association == 0 {
		return nil
	}
	if newRoleIDs != nil {
		for _, id := range newRoleIDs {
			if id == super.ID {
				return nil
			}
		}
	}
	var count int64
	db.Table("users").Joins("JOIN user_roles ON user_roles.user_id = users.id").Where("user_roles.role_id = ? AND users.status = ?", super.ID, "ENABLED").Count(&count)
	if count <= 1 {
		return errors.New("at least one enabled super administrator must remain")
	}
	return nil
}

func (a *App) listRoles(c *gin.Context) {
	current, size := pagination(c)
	query := a.dbFor(c).Model(&Role{})
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", like, like)
	}
	var total int64
	query.Count(&total)
	var roles []Role
	if err := query.Order("id").Offset((current - 1) * size).Limit(size).Find(&roles).Error; err != nil {
		fail(c, 500, "INTERNAL", "query roles failed")
		return
	}
	ok(c, page{Records: roles, Current: current, Size: size, Total: total})
}

type roleInput struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Status      string `json:"status"`
	DataScope   string `json:"dataScope"`
}

func normalizeDataScope(value string) string {
	value = strings.ToUpper(strings.TrimSpace(value))
	if value == "" {
		return authz.ScopeAll
	}
	if _, exists := map[string]struct{}{authz.ScopeAll: {}, authz.ScopeDepartmentAndChildren: {}, authz.ScopeDepartment: {}, authz.ScopeSelf: {}}[value]; exists {
		return value
	}
	return ""
}

func (a *App) createRole(c *gin.Context) {
	var raw struct {
		Code string `json:"code" binding:"required"`
		roleInput
	}
	if !bind(c, &raw) {
		return
	}
	code := strings.ToLower(strings.TrimSpace(raw.Code))
	if code == "" {
		fail(c, 400, "INVALID_CODE", "role code is required")
		return
	}
	status := normalizeStatus(raw.Status)
	if status == "" {
		fail(c, 400, "INVALID_STATUS", "invalid status")
		return
	}
	dataScope := normalizeDataScope(raw.DataScope)
	if dataScope == "" {
		fail(c, 400, "INVALID_DATA_SCOPE", "invalid dataScope")
		return
	}
	if identity, ok := currentIdentity(c); ok && !identity.IsSuper {
		if scopeRank(dataScope) > scopeRank(authz.EffectiveScope(identitySubject(identity))) {
			fail(c, http.StatusForbidden, "ROLE_SCOPE_ESCALATION", "cannot create a role with a broader data scope than your own")
			return
		}
	}
	role := Role{Code: code, Name: strings.TrimSpace(raw.Name), Description: strings.TrimSpace(raw.Description), Status: status, DataScope: dataScope, MenuPermissionVersion: 1, APIPermissionVersion: 1}
	if err := a.dbFor(c).Create(&role).Error; err != nil {
		conflictOrBad(c, err)
		return
	}
	created(c, role)
}
func (a *App) getRole(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var role Role
	if err := a.dbFor(c).First(&role, id).Error; err != nil {
		notFoundOrInternal(c, err, "role")
		return
	}
	ok(c, role)
}
func (a *App) updateRole(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var input roleInput
	if !bind(c, &input) {
		return
	}
	var role Role
	if err := a.dbFor(c).First(&role, id).Error; err != nil {
		notFoundOrInternal(c, err, "role")
		return
	}
	if role.IsSystem {
		fail(c, 409, "SYSTEM_ROLE", "system role cannot be modified")
		return
	}
	status := normalizeStatus(input.Status)
	if status == "" {
		fail(c, 400, "INVALID_STATUS", "invalid status")
		return
	}
	dataScope := normalizeDataScope(input.DataScope)
	if dataScope == "" {
		fail(c, 400, "INVALID_DATA_SCOPE", "invalid dataScope")
		return
	}
	if identity, ok := currentIdentity(c); ok && !identity.IsSuper {
		if scopeRank(dataScope) > scopeRank(authz.EffectiveScope(identitySubject(identity))) {
			fail(c, http.StatusForbidden, "ROLE_SCOPE_ESCALATION", "cannot assign a broader data scope than your own")
			return
		}
	}
	if status != "ENABLED" {
		var setting SystemSetting
		if a.dbFor(c).First(&setting, 1).Error == nil && setting.RegistrationEnabled && setting.RegistrationRoleID != nil && *setting.RegistrationRoleID == id {
			fail(c, 409, "REGISTRATION_ROLE", "change or disable registration before disabling this role")
			return
		}
	}
	if err := a.dbFor(c).Model(&role).Updates(map[string]any{"name": strings.TrimSpace(input.Name), "description": strings.TrimSpace(input.Description), "status": status, "data_scope": dataScope}).Error; err != nil {
		conflictOrBad(c, err)
		return
	}
	if role.Status != status {
		if err := a.bumpUsersForRole(a.dbFor(c), id); err != nil {
			fail(c, 500, "AUTH_VERSION_UPDATE_FAILED", "could not invalidate affected users")
			return
		}
	}
	a.getRole(c)
}
func (a *App) deleteRole(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var role Role
	if err := a.dbFor(c).First(&role, id).Error; err != nil {
		notFoundOrInternal(c, err, "role")
		return
	}
	if role.IsSystem {
		fail(c, 409, "SYSTEM_ROLE", "system role cannot be deleted")
		return
	}
	var setting SystemSetting
	if a.dbFor(c).First(&setting, 1).Error == nil && setting.RegistrationRoleID != nil && *setting.RegistrationRoleID == id {
		fail(c, 409, "REGISTRATION_ROLE", "change the registration role before deleting this role")
		return
	}
	var users int64
	a.dbFor(c).Model(&UserRole{}).Where("role_id = ?", id).Count(&users)
	if users > 0 {
		fail(c, 409, "ROLE_IN_USE", "role is assigned to users")
		return
	}
	err := a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", id).Delete(&RoleMenuPermission{}).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id = ?", id).Delete(&RoleAPIResource{}).Error; err != nil {
			return err
		}
		return tx.Delete(&role).Error
	})
	if err != nil {
		fail(c, 500, "INTERNAL", "delete role failed")
		return
	}
	ok(c, gin.H{})
}

func (a *App) getRolePermissions(c *gin.Context) {
	if !a.requireSuperAdministrator(c) {
		return
	}
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var role Role
	if err := a.dbFor(c).First(&role, id).Error; err != nil {
		notFoundOrInternal(c, err, "role")
		return
	}
	var selectedMenus []Menu
	if err := a.dbFor(c).Table("menus").Joins("JOIN role_menu_permissions rmp ON rmp.menu_id = menus.id").Where("rmp.role_id = ?", id).Find(&selectedMenus).Error; err != nil {
		fail(c, 500, "INTERNAL", "query menu permissions failed")
		return
	}
	menuIDs := make([]uint, 0)
	buttonIDs := make([]uint, 0)
	apiIDs := make([]uint, 0)
	for _, menu := range selectedMenus {
		if menu.Type == "BUTTON" {
			buttonIDs = append(buttonIDs, menu.ID)
		} else {
			menuIDs = append(menuIDs, menu.ID)
		}
	}
	if err := a.dbFor(c).Model(&RoleAPIResource{}).Where("role_id = ?", id).Pluck("api_resource_id", &apiIDs).Error; err != nil {
		fail(c, 500, "INTERNAL", "query API permissions failed")
		return
	}
	menuETag, apiETag := fmt.Sprintf("\"%d\"", role.MenuPermissionVersion), fmt.Sprintf("\"%d\"", role.APIPermissionVersion)
	ok(c, gin.H{"menu": gin.H{"menuIds": menuIDs, "buttonIds": buttonIDs, "version": role.MenuPermissionVersion, "etag": menuETag}, "api": gin.H{"apiResourceIds": apiIDs, "version": role.APIPermissionVersion, "etag": apiETag}, "menuIds": menuIDs, "buttonIds": buttonIDs, "apiResourceIds": apiIDs, "menuPermissionVersion": role.MenuPermissionVersion, "apiPermissionVersion": role.APIPermissionVersion})
}
func (a *App) setRoleMenuPermissions(c *gin.Context) {
	if !a.requireSuperAdministrator(c) {
		return
	}
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var input struct {
		MenuIDs   []uint `json:"menuIds"`
		ButtonIDs []uint `json:"buttonIds"`
	}
	if !bind(c, &input) {
		return
	}
	version, okV := ifMatch(c)
	if !okV {
		return
	}
	err := a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		var role Role
		if err := tx.First(&role, id).Error; err != nil {
			return err
		}
		if role.IsSystem {
			return errSystemRolePermissions
		}
		if role.MenuPermissionVersion != version {
			return errVersionConflict
		}
		ids := uniqueIDs(append(input.MenuIDs, input.ButtonIDs...))
		if len(ids) > 0 {
			var count int64
			tx.Model(&Menu{}).Where("id IN ?", ids).Count(&count)
			if count != int64(len(ids)) {
				return errors.New("one or more menus do not exist")
			}
		}
		if len(input.MenuIDs) > 0 {
			var count int64
			tx.Model(&Menu{}).Where("id IN ? AND type <> ?", uniqueIDs(input.MenuIDs), "BUTTON").Count(&count)
			if count != int64(len(uniqueIDs(input.MenuIDs))) {
				return errInvalidMenuPermissionType
			}
		}
		if len(input.ButtonIDs) > 0 {
			var buttons []Menu
			if err := tx.Where("id IN ? AND type = ?", uniqueIDs(input.ButtonIDs), "BUTTON").Find(&buttons).Error; err != nil {
				return err
			}
			if len(buttons) != len(uniqueIDs(input.ButtonIDs)) {
				return errInvalidButtonParentPermission
			}
			selectedPages := make(map[uint]bool, len(input.MenuIDs))
			for _, menuID := range uniqueIDs(input.MenuIDs) {
				selectedPages[menuID] = true
			}
			for _, button := range buttons {
				if button.ParentID == nil || !selectedPages[*button.ParentID] {
					return errInvalidButtonParentPermission
				}
			}
		}
		if err := tx.Where("role_id = ?", id).Delete(&RoleMenuPermission{}).Error; err != nil {
			return err
		}
		for _, mid := range ids {
			if err := tx.Create(&RoleMenuPermission{RoleID: id, MenuID: mid}).Error; err != nil {
				return err
			}
		}
		result := tx.Model(&Role{}).Where("id = ? AND menu_permission_version = ?", id, version).Update("menu_permission_version", gorm.Expr("menu_permission_version + 1"))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errVersionConflict
		}
		return nil
	})
	if errors.Is(err, errVersionConflict) {
		var current Role
		_ = a.dbFor(c).First(&current, id).Error
		etag := fmt.Sprintf("\"%d\"", current.MenuPermissionVersion)
		c.Header("ETag", etag)
		failWithDetails(c, 409, "PERMISSION_VERSION_CONFLICT", "menu permissions changed; reload this tab", gin.H{"version": current.MenuPermissionVersion, "etag": etag})
		return
	}
	if errors.Is(err, errSystemRolePermissions) {
		fail(c, 409, "SYSTEM_ROLE", "system role permissions are managed by the platform")
		return
	}
	if errors.Is(err, errInvalidButtonParentPermission) {
		fail(c, 400, "INVALID_BUTTON_PARENT_PERMISSION", "button permission requires its parent page permission")
		return
	}
	if errors.Is(err, errInvalidMenuPermissionType) {
		fail(c, 400, "INVALID_MENU_PERMISSION_TYPE", "menuIds cannot contain button permissions")
		return
	}
	if err != nil {
		conflictOrBad(c, err)
		return
	}
	if err := a.bumpUsersForRole(a.dbFor(c), id); err != nil {
		fail(c, 500, "AUTH_VERSION_UPDATE_FAILED", "could not invalidate affected users")
		return
	}
	c.Header("ETag", fmt.Sprintf("\"%d\"", version+1))
	etag := fmt.Sprintf("\"%d\"", version+1)
	ok(c, gin.H{"version": version + 1, "etag": etag})
}
func (a *App) setRoleAPIPermissions(c *gin.Context) {
	if !a.requireSuperAdministrator(c) {
		return
	}
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var input struct {
		APIResourceIDs []uint `json:"apiResourceIds"`
	}
	if !bind(c, &input) {
		return
	}
	version, okV := ifMatch(c)
	if !okV {
		return
	}
	err := a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		var role Role
		if err := tx.First(&role, id).Error; err != nil {
			return err
		}
		if role.IsSystem {
			return errSystemRolePermissions
		}
		if role.APIPermissionVersion != version {
			return errVersionConflict
		}
		ids := uniqueIDs(input.APIResourceIDs)
		if len(ids) > 0 {
			var count int64
			tx.Model(&APIResource{}).Where("id IN ? AND access_type = ? AND lifecycle = ?", ids, AccessPermissioned, "ACTIVE").Count(&count)
			if count != int64(len(ids)) {
				return errors.New("only active permissioned APIs can be assigned")
			}
		}
		// Replace only currently assignable grants. Offline, disabled and pending-review
		// resources are historical facts and must survive an unrelated permission save.
		assignable := tx.Model(&APIResource{}).
			Select("id").
			Where("access_type = ? AND lifecycle = ?", AccessPermissioned, "ACTIVE")
		if err := tx.Where("role_id = ? AND api_resource_id IN (?)", id, assignable).Delete(&RoleAPIResource{}).Error; err != nil {
			return err
		}
		for _, apiID := range ids {
			if err := tx.Create(&RoleAPIResource{RoleID: id, APIResourceID: apiID}).Error; err != nil {
				return err
			}
		}
		result := tx.Model(&Role{}).Where("id = ? AND api_permission_version = ?", id, version).Update("api_permission_version", gorm.Expr("api_permission_version + 1"))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errVersionConflict
		}
		return nil
	})
	if errors.Is(err, errVersionConflict) {
		var current Role
		_ = a.dbFor(c).First(&current, id).Error
		etag := fmt.Sprintf("\"%d\"", current.APIPermissionVersion)
		c.Header("ETag", etag)
		failWithDetails(c, 409, "PERMISSION_VERSION_CONFLICT", "API permissions changed; reload this tab", gin.H{"version": current.APIPermissionVersion, "etag": etag})
		return
	}
	if errors.Is(err, errSystemRolePermissions) {
		fail(c, 409, "SYSTEM_ROLE", "system role permissions are managed by the platform")
		return
	}
	if err != nil {
		conflictOrBad(c, err)
		return
	}
	if err := a.bumpUsersForRole(a.dbFor(c), id); err != nil {
		fail(c, 500, "AUTH_VERSION_UPDATE_FAILED", "could not invalidate affected users")
		return
	}
	c.Header("ETag", fmt.Sprintf("\"%d\"", version+1))
	etag := fmt.Sprintf("\"%d\"", version+1)
	ok(c, gin.H{"version": version + 1, "etag": etag})
}

var errVersionConflict = errors.New("version conflict")
var errSystemRolePermissions = errors.New("system role permissions are immutable")
var errInvalidButtonParentPermission = errors.New("button permission requires parent page permission")
var errInvalidMenuPermissionType = errors.New("menuIds cannot contain buttons")

func (a *App) requireSuperAdministrator(c *gin.Context) bool {
	identity, ok := currentIdentity(c)
	if !ok {
		fail(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
		return false
	}
	if !identity.IsSuper {
		fail(c, http.StatusForbidden, "SUPER_ADMIN_REQUIRED", "only a super administrator may manage role permissions")
		return false
	}
	return true
}

func ifMatch(c *gin.Context) (uint64, bool) {
	value := strings.Trim(c.GetHeader("If-Match"), "\"")
	version, err := strconv.ParseUint(value, 10, 64)
	if err != nil || version == 0 {
		fail(c, http.StatusPreconditionRequired, "IF_MATCH_REQUIRED", "valid If-Match version is required")
		return 0, false
	}
	return version, true
}
func (a *App) bumpUsersForRole(db *gorm.DB, roleID uint) error {
	return db.Exec("UPDATE users SET auth_version = auth_version + 1 WHERE id IN (SELECT user_id FROM user_roles WHERE role_id = ?)", roleID).Error
}
func normalizeStatus(value string) string {
	value = strings.ToUpper(strings.TrimSpace(value))
	if value == "" {
		return "ENABLED"
	}
	if value != "ENABLED" && value != "DISABLED" {
		return ""
	}
	return value
}
func uniqueIDs(ids []uint) []uint {
	seen := map[uint]bool{}
	result := make([]uint, 0, len(ids))
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			result = append(result, id)
		}
	}
	return result
}
func validateDepartment(tx *gorm.DB, id *uint) error {
	if id == nil {
		return nil
	}
	var count int64
	tx.Model(&Department{}).Where("id = ? AND status = ?", *id, "ENABLED").Count(&count)
	if count == 0 {
		return errors.New("department does not exist or is disabled")
	}
	return nil
}
func validateRoles(tx *gorm.DB, ids []uint, allowSystem bool) error {
	ids = uniqueIDs(ids)
	if len(ids) == 0 {
		return nil
	}
	query := tx.Model(&Role{}).Where("id IN ? AND status = ?", ids, "ENABLED")
	if !allowSystem {
		query = query.Where("is_system = ?", false)
	}
	var count int64
	query.Count(&count)
	if count != int64(len(ids)) {
		return errors.New("one or more roles do not exist or are disabled")
	}
	return nil
}
func conflictOrBad(c *gin.Context, err error) {
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "unique") || strings.Contains(message, "duplicate") {
		fail(c, 409, "CONFLICT", err.Error())
	} else {
		fail(c, 400, "INVALID_ARGUMENT", err.Error())
	}
}
func notFoundOrInternal(c *gin.Context, err error, resource string) {
	if err == nil || isNotFound(err) {
		fail(c, 404, "NOT_FOUND", resource+" not found")
	} else {
		fail(c, 500, "INTERNAL", err.Error())
	}
}
func timeNow() any { return time.Now().UTC() }
