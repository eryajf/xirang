package system

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Identity struct {
	User      User
	Roles     []Role
	SessionID string
	IsSuper   bool
}

const (
	loginAttemptWindow         = time.Minute
	maxLoginAttemptKeys        = 10000
	maxLoginAttemptsPerIP      = 30
	maxRegistrationAttemptKeys = 10000
)

func currentIdentity(c *gin.Context) (Identity, bool) {
	value, ok := c.Get("identity")
	if !ok {
		return Identity{}, false
	}
	identity, ok := value.(Identity)
	return identity, ok
}

func (a *App) authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			fail(c, 401, "UNAUTHENTICATED", "missing bearer token")
			return
		}
		claims, err := a.parseAccessToken(strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")))
		if err != nil {
			fail(c, 401, "UNAUTHENTICATED", err.Error())
			return
		}
		id, err := strconv.ParseUint(claims.Subject, 10, 64)
		if err != nil {
			fail(c, 401, "UNAUTHENTICATED", "invalid subject")
			return
		}
		var user User
		if err := a.dbFor(c).First(&user, uint(id)).Error; err != nil || user.Status != "ENABLED" || user.AuthVersion != claims.AuthVersion {
			fail(c, 401, "AUTHORIZATION_CHANGED", "session is no longer valid")
			return
		}
		var session RefreshSession
		if err := a.dbFor(c).First(&session, "id = ? AND user_id = ?", claims.SessionID, user.ID).Error; err != nil || session.RevokedAt != nil || session.ExpiresAt.Before(time.Now()) {
			fail(c, 401, "UNAUTHENTICATED", "session has expired")
			return
		}
		var roles []Role
		if err := a.dbFor(c).Table("roles").Joins("JOIN user_roles ON user_roles.role_id = roles.id").Where("user_roles.user_id = ? AND roles.status = ?", user.ID, "ENABLED").Find(&roles).Error; err != nil {
			fail(c, 500, "INTERNAL", "load roles failed")
			return
		}
		identity := Identity{User: user, Roles: roles, SessionID: claims.SessionID}
		for _, role := range roles {
			if role.Code == "super_admin" {
				identity.IsSuper = true
			}
		}
		c.Set("identity", identity)
		c.Next()
	}
}

func (a *App) authorize(meta RouteMeta) gin.HandlerFunc {
	return func(c *gin.Context) {
		identity, ok := currentIdentity(c)
		if !ok {
			fail(c, 401, "UNAUTHENTICATED", "authentication required")
			return
		}
		if identity.IsSuper {
			c.Next()
			return
		}
		if meta.AccessType == AccessInternal {
			fail(c, 403, "FORBIDDEN", "super administrator required")
			return
		}
		a.refreshAuthorizationSnapshot(c)
		snapshot, _ := a.authorizationSnapshot.Load().(*authorizationSnapshot)
		if !snapshot.allows(identity.User.ID, meta.Method, meta.Path) {
			fail(c, 403, "FORBIDDEN", "API permission denied")
			return
		}
		c.Next()
	}
}

// refreshAuthorizationSnapshot provides bounded cross-instance convergence.
// Transaction commits update the local snapshot immediately; this periodic
// database refresh also observes changes committed by another process.
func (a *App) refreshAuthorizationSnapshot(c *gin.Context) {
	if _, exists := c.Get(transactionContextKey); exists {
		return
	}
	a.authorizationRefreshMu.Lock()
	defer a.authorizationRefreshMu.Unlock()
	last := time.Unix(0, a.authorizationSnapshotAt.Load())
	if time.Since(last) < 5*time.Second {
		return
	}
	snapshot, err := a.buildAuthorizationSnapshot(a.db)
	if err != nil {
		return
	}
	a.authorizationSnapshot.Store(snapshot)
	a.authorizationSnapshotAt.Store(time.Now().UnixNano())
}

func (a *App) requireCSRF(c *gin.Context) bool {
	cookie, err := c.Cookie("xirang_csrf")
	if err != nil || cookie == "" || subtleToken(cookie, c.GetHeader("X-CSRF-Token")) == false {
		fail(c, 403, "CSRF_INVALID", "CSRF token mismatch")
		return false
	}
	origin := c.GetHeader("Origin")
	if origin == "" {
		origin = c.GetHeader("Referer")
	}
	if origin == "" {
		fail(c, 403, "CSRF_INVALID", "origin or referer is required")
		return false
	}
	requestOrigin, parseErr := url.Parse(origin)
	if parseErr != nil || requestOrigin.Scheme == "" || requestOrigin.Host == "" {
		fail(c, 403, "CSRF_INVALID", "origin is invalid")
		return false
	}
	allowed := false
	for _, candidate := range a.cfg.AllowedOrigins {
		parsed, err := url.Parse(candidate)
		if err == nil && strings.EqualFold(parsed.Scheme, requestOrigin.Scheme) && strings.EqualFold(parsed.Host, requestOrigin.Host) {
			allowed = true
			break
		}
	}
	if !allowed {
		fail(c, 403, "ORIGIN_NOT_ALLOWED", "origin is not allowed")
		return false
	}
	return true
}

func (a *App) csrf() gin.HandlerFunc {
	return func(c *gin.Context) {
		if a.requireCSRF(c) {
			c.Next()
		}
	}
}

func subtleToken(a, b string) bool { return len(a) == len(b) && tokenHash(a) == tokenHash(b) }

func (a *App) setSessionCookies(c *gin.Context, refresh, csrf string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("xirang_refresh", refresh, int(refreshTTL.Seconds()), "/api/v1/auth", "", a.cfg.SecureCookies, true)
	c.SetCookie("xirang_csrf", csrf, int(refreshTTL.Seconds()), "/", "", a.cfg.SecureCookies, false)
}
func (a *App) clearSessionCookies(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("xirang_refresh", "", -1, "/api/v1/auth", "", a.cfg.SecureCookies, true)
	c.SetCookie("xirang_csrf", "", -1, "/", "", a.cfg.SecureCookies, false)
}

func (a *App) issueSession(tx *gorm.DB, c *gin.Context, user User, familyID string) (string, string, string, error) {
	refresh, err := randomToken(32)
	if err != nil {
		return "", "", "", err
	}
	csrf, err := randomToken(24)
	if err != nil {
		return "", "", "", err
	}
	sid, err := newID()
	if err != nil {
		return "", "", "", err
	}
	if familyID == "" {
		familyID, err = newID()
		if err != nil {
			return "", "", "", err
		}
	}
	session := RefreshSession{ID: sid, FamilyID: familyID, UserID: user.ID, TokenHash: tokenHash(refresh), ExpiresAt: time.Now().UTC().Add(refreshTTL), IPAddress: c.ClientIP(), UserAgent: c.Request.UserAgent(), CreatedAt: time.Now().UTC()}
	if err := tx.Create(&session).Error; err != nil {
		return "", "", "", err
	}
	access, err := a.signAccessToken(user, sid)
	if err != nil {
		return "", "", "", err
	}
	a.setSessionCookies(c, refresh, csrf)
	return access, csrf, sid, nil
}

func (a *App) login(c *gin.Context) {
	var input struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if !bind(c, &input) {
		return
	}
	username := strings.ToLower(strings.TrimSpace(input.Username))
	if !a.allowLoginAttempt(c.ClientIP(), username) {
		fail(c, http.StatusTooManyRequests, "LOGIN_RATE_LIMITED", "too many login attempts; try again later")
		return
	}
	var user User
	err := a.dbFor(c).Where("username = ?", username).First(&user).Error
	valid := err == nil && verifyPassword(user.PasswordHash, input.Password)
	if err != nil {
		burnPasswordCheck(input.Password)
	}
	if !valid {
		fail(c, 401, "INVALID_CREDENTIALS", "invalid username or password")
		return
	}
	a.clearLoginAttempts(c.ClientIP(), username)
	if user.Status != "ENABLED" {
		fail(c, 403, "USER_DISABLED", "user is disabled")
		return
	}
	access, csrf, _, err := a.issueSession(a.dbFor(c), c, user, "")
	if err != nil {
		fail(c, 500, "INTERNAL", "create session failed")
		return
	}
	user.PasswordHash = ""
	ok(c, gin.H{"accessToken": access, "expiresIn": int(accessTTL.Seconds()), "csrfToken": csrf, "user": a.userProfile(user)})
}

func (a *App) allowLoginAttempt(ip, username string) bool {
	return a.allowLoginAttemptAt(ip, username, time.Now())
}

// A bounded cache rejects new keys at capacity rather than evicting active
// limits, while a per-IP cap stops a single host from exhausting the global
// table with random usernames.
func (a *App) allowLoginAttemptAt(ip, username string, now time.Time) bool {
	if len(username) > 64 {
		return false
	}
	key := ip + "|" + username
	a.loginRateMu.Lock()
	defer a.loginRateMu.Unlock()
	if a.loginAttempts == nil {
		a.loginAttempts = make(map[string][]time.Time)
	}
	if a.loginIPAttempts == nil {
		a.loginIPAttempts = make(map[string][]time.Time)
	}
	cutoff := now.Add(-loginAttemptWindow)
	if a.loginAttemptsCleanedAt.IsZero() || now.Sub(a.loginAttemptsCleanedAt) >= loginAttemptWindow {
		for candidate, recorded := range a.loginAttempts {
			if len(recorded) == 0 || !recorded[len(recorded)-1].After(cutoff) {
				delete(a.loginAttempts, candidate)
			}
		}
		for candidateIP, recorded := range a.loginIPAttempts {
			if len(recorded) == 0 || !recorded[len(recorded)-1].After(cutoff) {
				delete(a.loginIPAttempts, candidateIP)
			}
		}
		a.loginAttemptsCleanedAt = now
	}
	ipRecorded, ipExists := a.loginIPAttempts[ip]
	if !ipExists && len(a.loginIPAttempts) >= maxLoginAttemptKeys {
		return false
	}
	activeIP := ipRecorded[:0]
	for _, at := range ipRecorded {
		if at.After(cutoff) {
			activeIP = append(activeIP, at)
		}
	}
	if len(activeIP) >= maxLoginAttemptsPerIP {
		a.loginIPAttempts[ip] = activeIP
		return false
	}
	attempts, exists := a.loginAttempts[key]
	if !exists && len(a.loginAttempts) >= maxLoginAttemptKeys {
		return false
	}
	active := attempts[:0]
	for _, at := range attempts {
		if at.After(cutoff) {
			active = append(active, at)
		}
	}
	if len(active) >= 10 {
		a.loginAttempts[key] = active
		return false
	}
	a.loginIPAttempts[ip] = append(activeIP, now)
	a.loginAttempts[key] = append(active, now)
	return true
}

func (a *App) clearLoginAttempts(ip, username string) {
	a.loginRateMu.Lock()
	delete(a.loginAttempts, ip+"|"+username)
	a.loginRateMu.Unlock()
}

func (a *App) refresh(c *gin.Context) {
	if !a.requireCSRF(c) {
		return
	}
	token, err := c.Cookie("xirang_refresh")
	if err != nil {
		fail(c, 401, "UNAUTHENTICATED", "refresh token missing")
		return
	}
	var existing RefreshSession
	if err := a.dbFor(c).Where("token_hash = ?", tokenHash(token)).First(&existing).Error; err != nil {
		a.clearSessionCookies(c)
		fail(c, 401, "UNAUTHENTICATED", "refresh token is invalid")
		return
	}
	if existing.RevokedAt != nil {
		now := time.Now().UTC()
		if err := a.dbFor(c).Model(&RefreshSession{}).Where("family_id = ? AND revoked_at IS NULL", existing.FamilyID).Update("revoked_at", now).Error; err != nil {
			fail(c, 500, "SESSION_REVOKE_FAILED", "could not revoke compromised session family")
			return
		}
		c.Set("commitSecurityFailure", true)
		a.clearSessionCookies(c)
		fail(c, 401, "REFRESH_REUSED", "refresh token reuse detected")
		return
	}
	var response gin.H
	err = a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		var old RefreshSession
		if err := tx.Where("token_hash = ?", tokenHash(token)).First(&old).Error; err != nil {
			return err
		}
		if old.RevokedAt != nil {
			return errors.New("refresh token was already used")
		}
		if old.ExpiresAt.Before(time.Now()) {
			return errors.New("refresh token expired")
		}
		var user User
		if err := tx.First(&user, old.UserID).Error; err != nil || user.Status != "ENABLED" {
			return errors.New("user unavailable")
		}
		now := time.Now().UTC()
		if err := tx.Model(&old).Update("revoked_at", now).Error; err != nil {
			return err
		}
		access, csrf, replacementID, err := a.issueSession(tx, c, user, old.FamilyID)
		if err != nil {
			return err
		}
		if err := tx.Model(&old).Update("replaced_by_id", replacementID).Error; err != nil {
			return err
		}
		response = gin.H{"accessToken": access, "expiresIn": int(accessTTL.Seconds()), "csrfToken": csrf}
		return nil
	})
	if err != nil {
		a.clearSessionCookies(c)
		fail(c, 401, "UNAUTHENTICATED", err.Error())
		return
	}
	ok(c, response)
}

func (a *App) logout(c *gin.Context) {
	token, _ := c.Cookie("xirang_refresh")
	now := time.Now().UTC()
	if token != "" {
		if err := a.dbFor(c).Model(&RefreshSession{}).Where("token_hash = ? AND revoked_at IS NULL", tokenHash(token)).Update("revoked_at", now).Error; err != nil {
			fail(c, 500, "SESSION_REVOKE_FAILED", "could not revoke session")
			return
		}
	} else if identity, ok := currentIdentity(c); ok && identity.SessionID != "" {
		if err := a.dbFor(c).Model(&RefreshSession{}).Where("id = ? AND user_id = ? AND revoked_at IS NULL", identity.SessionID, identity.User.ID).Update("revoked_at", now).Error; err != nil {
			fail(c, 500, "SESSION_REVOKE_FAILED", "could not revoke session")
			return
		}
	}
	a.clearSessionCookies(c)
	ok(c, gin.H{})
}
func (a *App) logoutAll(c *gin.Context) {
	identity, _ := currentIdentity(c)
	now := time.Now().UTC()
	if err := a.dbFor(c).Model(&RefreshSession{}).Where("user_id = ? AND revoked_at IS NULL", identity.User.ID).Update("revoked_at", now).Error; err != nil {
		fail(c, 500, "SESSION_REVOKE_FAILED", "could not revoke sessions")
		return
	}
	a.clearSessionCookies(c)
	ok(c, gin.H{})
}

func (a *App) me(c *gin.Context) {
	identity, _ := currentIdentity(c)
	profile := a.userProfile(identity.User)
	roleCodes := make([]string, 0, len(identity.Roles))
	for _, role := range identity.Roles {
		roleCodes = append(roleCodes, role.Code)
	}
	buttons := make([]string, 0)
	var btnErr error
	if identity.IsSuper {
		btnErr = a.dbFor(c).Model(&Menu{}).Where("type = ? AND status = ?", "BUTTON", "ENABLED").Distinct().Pluck("auth_mark", &buttons).Error
	} else {
		btnErr = a.dbFor(c).Table("menus").Joins("JOIN role_menu_permissions rmp ON rmp.menu_id = menus.id").Joins("JOIN user_roles ur ON ur.role_id = rmp.role_id").Where("ur.user_id = ? AND menus.type = ? AND menus.status = ?", identity.User.ID, "BUTTON", "ENABLED").Distinct().Pluck("menus.auth_mark", &buttons).Error
	}
	if btnErr != nil {
		fail(c, 500, "INTERNAL", "load button permissions failed")
		return
	}
	profile["roles"] = roleCodes
	profile["buttons"] = buttons
	profile["user"] = identity.User
	ok(c, profile)
}

func (a *App) updateProfile(c *gin.Context) {
	var input struct {
		Nickname    string `json:"nickname"`
		DisplayName string `json:"displayName"`
		Email       string `json:"email"`
		Phone       string `json:"phone"`
		Avatar      string `json:"avatar"`
	}
	if !bind(c, &input) {
		return
	}
	nickname := strings.TrimSpace(input.Nickname)
	if nickname == "" {
		nickname = strings.TrimSpace(input.DisplayName)
	}
	if nickname == "" || len(nickname) > 64 {
		fail(c, 400, "INVALID_DISPLAY_NAME", "displayName must contain 1 to 64 characters")
		return
	}
	avatar := strings.TrimSpace(input.Avatar)
	if avatar != "" {
		if err := validateBrandURL(avatar); err != nil {
			fail(c, 400, "INVALID_AVATAR", "avatar must be an HTTPS URL or local asset")
			return
		}
	}
	identity, _ := currentIdentity(c)
	updates := map[string]any{
		"nickname": nickname,
		"email":    strings.TrimSpace(input.Email),
		"phone":    strings.TrimSpace(input.Phone),
		"avatar":   avatar,
	}
	if err := a.dbFor(c).Model(&User{}).Where("id = ?", identity.User.ID).Updates(updates).Error; err != nil {
		fail(c, 500, "INTERNAL", "update profile failed")
		return
	}
	var updated User
	if err := a.dbFor(c).First(&updated, identity.User.ID).Error; err != nil {
		fail(c, 500, "INTERNAL", "reload profile failed")
		return
	}
	ok(c, a.userProfile(updated))
}

func (a *App) listSessions(c *gin.Context) {
	identity, _ := currentIdentity(c)
	var sessions []RefreshSession
	if err := a.dbFor(c).
		Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", identity.User.ID, time.Now().UTC()).
		Order("created_at DESC").
		Find(&sessions).Error; err != nil {
		fail(c, 500, "INTERNAL", "query sessions failed")
		return
	}
	items := make([]gin.H, 0, len(sessions))
	for _, session := range sessions {
		items = append(items, gin.H{
			"id":        session.ID,
			"ipAddress": session.IPAddress,
			"userAgent": session.UserAgent,
			"createdAt": session.CreatedAt,
			"expiresAt": session.ExpiresAt,
			"isCurrent": session.ID == identity.SessionID,
		})
	}
	ok(c, items)
}

func (a *App) revokeSession(c *gin.Context) {
	sessionID := strings.TrimSpace(c.Param("id"))
	if sessionID == "" {
		fail(c, 400, "INVALID_ARGUMENT", "session id is required")
		return
	}
	identity, _ := currentIdentity(c)
	now := time.Now().UTC()
	result := a.dbFor(c).Model(&RefreshSession{}).
		Where("id = ? AND user_id = ? AND revoked_at IS NULL", sessionID, identity.User.ID).
		Update("revoked_at", now)
	if result.Error != nil {
		fail(c, 500, "SESSION_REVOKE_FAILED", "could not revoke session")
		return
	}
	if result.RowsAffected == 0 {
		fail(c, 404, "NOT_FOUND", "session not found")
		return
	}
	if sessionID == identity.SessionID {
		a.clearSessionCookies(c)
	}
	ok(c, gin.H{"id": sessionID})
}

func (a *App) userProfile(user User) gin.H {
	return gin.H{
		"userId":      user.ID,
		"userName":    user.Username,
		"username":    user.Username,
		"displayName": user.Nickname,
		"nickname":    user.Nickname,
		"email":       user.Email,
		"phone":       user.Phone,
		"status":      user.Status,
		"avatar":      user.Avatar,
	}
}

func (a *App) changePassword(c *gin.Context) {
	var input struct {
		OldPassword     string `json:"oldPassword"`
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword" binding:"required"`
	}
	if !bind(c, &input) {
		return
	}
	if input.OldPassword == "" {
		input.OldPassword = input.CurrentPassword
	}
	if input.OldPassword == "" {
		fail(c, 400, "INVALID_PASSWORD", "current password is required")
		return
	}
	identity, _ := currentIdentity(c)
	if !verifyPassword(identity.User.PasswordHash, input.OldPassword) {
		fail(c, 400, "INVALID_PASSWORD", "old password is incorrect")
		return
	}
	hash, err := hashPassword(input.NewPassword)
	if err != nil {
		fail(c, 400, "INVALID_PASSWORD", err.Error())
		return
	}
	err = a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&User{}).Where("id = ?", identity.User.ID).Updates(map[string]any{"password_hash": hash, "auth_version": gorm.Expr("auth_version + 1")}).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		return tx.Model(&RefreshSession{}).Where("user_id = ? AND revoked_at IS NULL", identity.User.ID).Update("revoked_at", now).Error
	})
	if err != nil {
		fail(c, 500, "INTERNAL", "password update failed")
		return
	}
	a.clearSessionCookies(c)
	ok(c, gin.H{})
}

func (a *App) registerUser(c *gin.Context) {
	if !a.allowRegistrationAttempt(c.ClientIP()) {
		fail(c, 429, "RATE_LIMITED", "too many registration attempts; retry later")
		return
	}
	var input struct {
		Username string `json:"username" binding:"required"`
		Nickname string `json:"nickname"`
		Password string `json:"password" binding:"required"`
		Email    string `json:"email"`
	}
	if !bind(c, &input) {
		return
	}
	var setting SystemSetting
	if a.dbFor(c).First(&setting, 1).Error != nil || !setting.RegistrationEnabled || setting.RegistrationRoleID == nil {
		fail(c, 403, "REGISTRATION_DISABLED", "registration is disabled")
		return
	}
	username := strings.ToLower(strings.TrimSpace(input.Username))
	if len(username) < 3 || len(username) > 64 {
		fail(c, 400, "INVALID_USERNAME", "username must contain 3 to 64 characters")
		return
	}
	if strings.TrimSpace(input.Nickname) == "" {
		input.Nickname = username
	}
	hash, err := hashPassword(input.Password)
	if err != nil {
		fail(c, 400, "INVALID_PASSWORD", err.Error())
		return
	}
	user := User{Username: username, Nickname: strings.TrimSpace(input.Nickname), PasswordHash: hash, Email: strings.TrimSpace(input.Email), Status: "ENABLED", AuthVersion: 1}
	err = a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		var role Role
		if err := tx.First(&role, *setting.RegistrationRoleID).Error; err != nil || role.IsSystem || role.Status != "ENABLED" {
			return errors.New("registration role is unavailable")
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		return tx.Create(&UserRole{UserID: user.ID, RoleID: role.ID}).Error
	})
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			fail(c, 409, "USERNAME_EXISTS", "username already exists")
		} else {
			fail(c, 400, "REGISTRATION_FAILED", err.Error())
		}
		return
	}
	user.PasswordHash = ""
	created(c, user)
}

func (a *App) allowRegistrationAttempt(ip string) bool {
	a.registrationRateMu.Lock()
	defer a.registrationRateMu.Unlock()
	if a.registrationAttempts == nil {
		a.registrationAttempts = make(map[string][]time.Time)
	}
	now := time.Now().UTC()
	cutoff := now.Add(-time.Minute)
	if a.registrationAttemptsCleanedAt.IsZero() || now.Sub(a.registrationAttemptsCleanedAt) >= time.Minute {
		for candidate, recorded := range a.registrationAttempts {
			if len(recorded) == 0 || !recorded[len(recorded)-1].After(cutoff) {
				delete(a.registrationAttempts, candidate)
			}
		}
		a.registrationAttemptsCleanedAt = now
	}
	recorded, exists := a.registrationAttempts[ip]
	if !exists && len(a.registrationAttempts) >= maxRegistrationAttemptKeys {
		return false
	}
	attempts := recorded[:0]
	for _, attempt := range recorded {
		if attempt.After(cutoff) {
			attempts = append(attempts, attempt)
		}
	}
	if len(attempts) >= 5 {
		a.registrationAttempts[ip] = attempts
		return false
	}
	a.registrationAttempts[ip] = append(attempts, now)
	return true
}
