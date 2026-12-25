package system

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type settingInput struct {
	SiteName            string `json:"siteName" binding:"required"`
	SiteShortName       string `json:"siteShortName" binding:"required"`
	SiteDescription     string `json:"siteDescription"`
	LogoURL             string `json:"logoUrl"`
	FaviconURL          string `json:"faviconUrl"`
	Copyright           string `json:"copyright"`
	DefaultLanguage     string `json:"defaultLanguage"`
	DefaultLocale       string `json:"defaultLocale"`
	DefaultTimezone     string `json:"defaultTimezone"`
	Timezone            string `json:"timezone"`
	HomePath            string `json:"homePath"`
	DefaultHomeMenuID   *uint  `json:"defaultHomeMenuId"`
	RegistrationEnabled bool   `json:"registrationEnabled"`
	RegistrationRoleID  *uint  `json:"registrationRoleId"`
}

func publicSetting(value SystemSetting) gin.H {
	return gin.H{"siteName": value.SiteName, "siteShortName": value.SiteShortName, "siteDescription": value.SiteDescription, "logoUrl": value.LogoURL, "faviconUrl": value.FaviconURL, "copyright": value.Copyright, "defaultLanguage": value.DefaultLanguage, "defaultLocale": value.DefaultLanguage, "defaultTimezone": value.DefaultTimezone, "timezone": value.DefaultTimezone, "homePath": "", "defaultHomeMenuId": value.DefaultHomeMenuID, "registrationEnabled": value.RegistrationEnabled, "version": value.Version}
}
func (a *App) publicSettings(c *gin.Context) {
	var value SystemSetting
	if err := a.dbFor(c).First(&value, 1).Error; err != nil {
		fail(c, 500, "INTERNAL", "load settings failed")
		return
	}
	data := publicSetting(value)
	if value.DefaultHomeMenuID != nil {
		var menu Menu
		if a.dbFor(c).First(&menu, *value.DefaultHomeMenuID).Error == nil {
			data["homePath"] = menu.Path
		}
	}
	ok(c, data)
}
func (a *App) getSettings(c *gin.Context) {
	var value SystemSetting
	if err := a.dbFor(c).First(&value, 1).Error; err != nil {
		fail(c, 500, "INTERNAL", "load settings failed")
		return
	}
	c.Header("ETag", fmt.Sprintf("\"%d\"", value.Version))
	data := publicSetting(value)
	data["id"] = value.ID
	data["registrationRoleId"] = value.RegistrationRoleID
	data["updatedBy"] = value.UpdatedBy
	data["updatedAt"] = value.UpdatedAt
	if value.DefaultHomeMenuID != nil {
		var menu Menu
		if a.dbFor(c).First(&menu, *value.DefaultHomeMenuID).Error == nil {
			data["homePath"] = menu.Path
		}
	}
	ok(c, data)
}
func (a *App) updateSettings(c *gin.Context) {
	version, okV := ifMatch(c)
	if !okV {
		return
	}
	var input settingInput
	if !bind(c, &input) {
		return
	}
	if strings.TrimSpace(input.SiteName) == "" || strings.TrimSpace(input.SiteShortName) == "" {
		fail(c, 400, "INVALID_BRANDING", "siteName and siteShortName are required")
		return
	}
	if input.DefaultLanguage == "" {
		input.DefaultLanguage = input.DefaultLocale
	}
	if input.DefaultTimezone == "" {
		input.DefaultTimezone = input.Timezone
	}
	if input.DefaultLanguage != "zh-CN" && input.DefaultLanguage != "en-US" {
		fail(c, 400, "INVALID_LANGUAGE", "language must be zh-CN or en-US")
		return
	}
	if _, err := time.LoadLocation(input.DefaultTimezone); err != nil {
		fail(c, 400, "INVALID_TIMEZONE", "timezone must be a valid IANA timezone")
		return
	}
	if err := validateBrandURL(input.LogoURL); err != nil {
		fail(c, 400, "INVALID_LOGO", err.Error())
		return
	}
	if err := validateBrandURL(input.FaviconURL); err != nil {
		fail(c, 400, "INVALID_FAVICON", err.Error())
		return
	}
	identity, _ := currentIdentity(c)
	err := a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		var value SystemSetting
		if err := tx.First(&value, 1).Error; err != nil {
			return err
		}
		if value.Version != version {
			return errVersionConflict
		}
		if input.DefaultHomeMenuID != nil {
			var count int64
			tx.Model(&Menu{}).Where("id = ? AND type = ? AND status = ?", *input.DefaultHomeMenuID, "PAGE", "ENABLED").Count(&count)
			if count == 0 {
				return errors.New("default home must be an enabled PAGE menu")
			}
		}
		if input.RegistrationEnabled {
			if input.RegistrationRoleID == nil {
				return errors.New("registration role is required")
			}
			var role Role
			if err := tx.First(&role, *input.RegistrationRoleID).Error; err != nil || role.Status != "ENABLED" || role.IsSystem {
				return errors.New("registration role must be an enabled non-system role")
			}
		}
		updates := map[string]any{"site_name": strings.TrimSpace(input.SiteName), "site_short_name": strings.TrimSpace(input.SiteShortName), "site_description": strings.TrimSpace(input.SiteDescription), "logo_url": strings.TrimSpace(input.LogoURL), "favicon_url": strings.TrimSpace(input.FaviconURL), "copyright": strings.TrimSpace(input.Copyright), "default_language": input.DefaultLanguage, "default_timezone": input.DefaultTimezone, "default_home_menu_id": input.DefaultHomeMenuID, "registration_enabled": input.RegistrationEnabled, "registration_role_id": input.RegistrationRoleID, "version": gorm.Expr("version + 1"), "updated_by": identity.User.ID}
		return tx.Model(&value).Updates(updates).Error
	})
	if errors.Is(err, errVersionConflict) {
		fail(c, 409, "VERSION_CONFLICT", "settings changed; reload and try again")
		return
	}
	if err != nil {
		conflictOrBad(c, err)
		return
	}
	c.Header("ETag", fmt.Sprintf("\"%d\"", version+1))
	a.getSettings(c)
}
func validateBrandURL(value string) error {
	if value == "" {
		return nil
	}
	if strings.HasPrefix(value, "/uploads/branding/") {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return errors.New("brand URL must be a local uploaded asset or an HTTPS URL")
	}
	return nil
}

func (a *App) uploadAsset(c *gin.Context) {
	// Uploaded assets are staged until the settings record references them. Clear
	// abandoned staging files opportunistically while keeping a 24-hour grace period.
	_ = cleanupStaleBrandAssets(a.dbFor(c), a.cfg.UploadDir, time.Now().UTC().Add(-24*time.Hour))
	const maxBrandAsset = 2 * 1024 * 1024
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBrandAsset+1024*1024)
	kind := strings.ToUpper(strings.TrimSpace(c.PostForm("kind")))
	if kind != "LOGO" && kind != "FAVICON" {
		fail(c, 400, "INVALID_ASSET_KIND", "kind must be LOGO or FAVICON")
		return
	}
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		fail(c, 400, "INVALID_FILE", "file is required and must not exceed 2 MiB")
		return
	}
	defer file.Close()
	if header.Size <= 0 || header.Size > maxBrandAsset {
		fail(c, 400, "INVALID_FILE", "file must not exceed 2 MiB")
		return
	}
	contentType, ext, err := validateImage(file, kind)
	if err != nil {
		fail(c, 400, "INVALID_FILE", err.Error())
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		fail(c, 400, "INVALID_FILE", "cannot read file")
		return
	}
	name, err := randomToken(18)
	if err != nil {
		fail(c, 500, "INTERNAL", "generate asset name failed")
		return
	}
	stored := name + ext
	path := filepath.Join(a.cfg.UploadDir, stored)
	destination, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		fail(c, 500, "INTERNAL", "store asset failed")
		return
	}
	written, copyErr := io.Copy(destination, io.LimitReader(file, maxBrandAsset+1))
	closeErr := destination.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(path)
		fail(c, 500, "INTERNAL", "store asset failed")
		return
	}
	if written <= 0 || written > maxBrandAsset {
		_ = os.Remove(path)
		fail(c, 400, "INVALID_FILE", "file must not exceed 2 MiB")
		return
	}
	registerRollback(c, func() { _ = os.Remove(path) })
	identity, _ := currentIdentity(c)
	uploaderID := identity.User.ID
	asset := SystemAsset{Kind: kind, OriginalName: filepath.Base(header.Filename), StoredName: stored, ContentType: contentType, Size: written, URL: "/uploads/branding/" + stored, UploadedBy: &uploaderID}
	if err := a.dbFor(c).Create(&asset).Error; err != nil {
		_ = os.Remove(path)
		fail(c, 500, "INTERNAL", "save asset metadata failed")
		return
	}
	created(c, asset)
}

func cleanupStaleBrandAssets(db *gorm.DB, uploadDir string, before time.Time) error {
	var setting SystemSetting
	if err := db.First(&setting, 1).Error; err != nil {
		return err
	}
	var assets []SystemAsset
	query := db.Where("kind IN ? AND created_at < ?", []string{"LOGO", "FAVICON"}, before.UTC())
	if setting.LogoURL != "" {
		query = query.Where("url <> ?", setting.LogoURL)
	}
	if setting.FaviconURL != "" {
		query = query.Where("url <> ?", setting.FaviconURL)
	}
	if err := query.Find(&assets).Error; err != nil {
		return err
	}
	for _, asset := range assets {
		if err := os.Remove(filepath.Join(uploadDir, filepath.Base(asset.StoredName))); err != nil && !os.IsNotExist(err) {
			return err
		}
		if err := db.Delete(&SystemAsset{}, asset.ID).Error; err != nil {
			return err
		}
	}
	return nil
}
func validateImage(file multipart.File, kind string) (string, string, error) {
	header := make([]byte, 512)
	n, err := file.Read(header)
	if err != nil && err != io.EOF {
		return "", "", err
	}
	contentType := http.DetectContentType(header[:n])
	allowed := map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp"}
	if kind == "FAVICON" {
		allowed["image/x-icon"] = ".ico"
		allowed["image/vnd.microsoft.icon"] = ".ico"
	}
	ext, ok := allowed[contentType]
	if !ok {
		return "", "", errors.New("unsupported image format")
	}
	return contentType, ext, nil
}
