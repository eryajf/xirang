package system

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	businessFileKind = "BUSINESS_FILE"
	maxBusinessFile  = 10 * 1024 * 1024
)

// listFiles returns only the caller's uploads unless the caller is a super
// administrator. This makes the storage API useful immediately without
// accidentally turning it into a shared, unaudited file browser.
func (a *App) listFiles(c *gin.Context) {
	current, size := pagination(c)
	identity, _ := currentIdentity(c)
	query := a.dbFor(c).Where("kind = ?", businessFileKind)
	if !identity.IsSuper {
		query = query.Where("uploaded_by = ?", identity.User.ID)
	}
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		query = query.Where("original_name LIKE ?", "%"+keyword+"%")
	}
	var total int64
	if err := query.Model(&SystemAsset{}).Count(&total).Error; err != nil {
		fail(c, 500, "INTERNAL", "query files failed")
		return
	}
	var assets []SystemAsset
	if err := query.Order("id DESC").Offset((current - 1) * size).Limit(size).Find(&assets).Error; err != nil {
		fail(c, 500, "INTERNAL", "query files failed")
		return
	}
	ok(c, page{Records: assets, Current: current, Size: size, Total: total})
}

func (a *App) uploadFile(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBusinessFile+1024*1024)
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		fail(c, 400, "INVALID_FILE", "file is required and must not exceed 10 MiB")
		return
	}
	defer file.Close()
	name := filepath.Base(strings.TrimSpace(header.Filename))
	if name == "." || name == "" || strings.ContainsRune(name, '\x00') {
		fail(c, 400, "INVALID_FILE", "file name is invalid")
		return
	}
	if header.Size <= 0 || header.Size > maxBusinessFile {
		fail(c, 400, "INVALID_FILE", "file must be between 1 byte and 10 MiB")
		return
	}
	contentType, stored, written, err := storeBusinessFile(a.cfg.BusinessFileDir, file, name)
	if err != nil {
		if errors.Is(err, errBusinessFileTooLarge) {
			fail(c, 400, "INVALID_FILE", "file must not exceed 10 MiB")
			return
		}
		fail(c, 500, "INTERNAL", "store file failed")
		return
	}
	path := filepath.Join(a.cfg.BusinessFileDir, stored)
	registerRollback(c, func() { _ = os.Remove(path) })
	identity, _ := currentIdentity(c)
	uploaderID := identity.User.ID
	asset := SystemAsset{Kind: businessFileKind, OriginalName: name, StoredName: stored, ContentType: contentType, Size: written, UploadedBy: &uploaderID}
	if err := a.dbFor(c).Create(&asset).Error; err != nil {
		_ = os.Remove(path)
		fail(c, 500, "INTERNAL", "save file metadata failed")
		return
	}
	asset.URL = "/api/v1/files/" + strconv.FormatUint(uint64(asset.ID), 10) + "/download"
	if err := a.dbFor(c).Model(&asset).Update("url", asset.URL).Error; err != nil {
		_ = os.Remove(path)
		fail(c, 500, "INTERNAL", "save file metadata failed")
		return
	}
	created(c, asset)
}

func (a *App) downloadFile(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var asset SystemAsset
	if err := a.dbFor(c).Where("kind = ?", businessFileKind).First(&asset, id).Error; err != nil {
		notFoundOrInternal(c, err, "file")
		return
	}
	identity, _ := currentIdentity(c)
	if !identity.IsSuper && (asset.UploadedBy == nil || *asset.UploadedBy != identity.User.ID) {
		fail(c, http.StatusForbidden, "FORBIDDEN", "file access is denied")
		return
	}
	path := filepath.Join(a.cfg.BusinessFileDir, filepath.Base(asset.StoredName))
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			fail(c, http.StatusNotFound, "FILE_NOT_FOUND", "stored file is missing")
			return
		}
		fail(c, 500, "INTERNAL", "read file failed")
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Type", asset.ContentType)
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": asset.OriginalName}))
	c.File(path)
}

func (a *App) deleteFile(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var asset SystemAsset
	if err := a.dbFor(c).Where("kind = ?", businessFileKind).First(&asset, id).Error; err != nil {
		notFoundOrInternal(c, err, "file")
		return
	}
	identity, _ := currentIdentity(c)
	if !identity.IsSuper && (asset.UploadedBy == nil || *asset.UploadedBy != identity.User.ID) {
		fail(c, http.StatusForbidden, "FORBIDDEN", "file access is denied")
		return
	}
	if err := a.dbFor(c).Delete(&SystemAsset{}, asset.ID).Error; err != nil {
		fail(c, 500, "INTERNAL", "delete file metadata failed")
		return
	}
	path := filepath.Join(a.cfg.BusinessFileDir, filepath.Base(asset.StoredName))
	registerPostCommit(c, func() { _ = os.Remove(path) })
	ok(c, gin.H{"id": asset.ID})
}

var errBusinessFileTooLarge = errors.New("business file is too large")

func storeBusinessFile(directory string, source io.Reader, originalName string) (contentType, stored string, written int64, err error) {
	header := make([]byte, 512)
	n, readErr := source.Read(header)
	if readErr != nil && readErr != io.EOF {
		return "", "", 0, readErr
	}
	contentType = http.DetectContentType(header[:n])
	token, err := randomToken(18)
	if err != nil {
		return "", "", 0, err
	}
	ext := strings.ToLower(filepath.Ext(originalName))
	if len(ext) > 16 || strings.ContainsAny(ext, "/\\") {
		ext = ""
	}
	stored = token + ext
	destinationPath := filepath.Join(directory, stored)
	destination, err := os.OpenFile(destinationPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return "", "", 0, err
	}
	succeeded := false
	defer func() {
		if closeErr := destination.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
		if !succeeded || err != nil {
			_ = os.Remove(destinationPath)
		}
	}()
	reader := io.MultiReader(bytes.NewReader(header[:n]), source)
	written, copyErr := io.Copy(destination, io.LimitReader(reader, maxBusinessFile+1))
	if copyErr != nil {
		return "", "", 0, copyErr
	}
	if written > maxBusinessFile {
		return "", "", 0, errBusinessFileTooLarge
	}
	succeeded = true
	return contentType, stored, written, nil
}
