package system

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (a *App) listAPIResources(c *gin.Context) {
	current, size := pagination(c)
	query := a.db.Model(&APIResource{})
	if group := c.Query("group"); group != "" {
		query = query.Where("api_group = ?", group)
	}
	if access := c.Query("accessType"); access != "" {
		query = query.Where("access_type = ?", access)
	}
	if lifecycle := c.Query("lifecycle"); lifecycle != "" {
		query = query.Where("lifecycle = ?", lifecycle)
	}
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("name LIKE ? OR path LIKE ? OR code LIKE ?", like, like, like)
	}
	var total int64
	query.Count(&total)
	var items []APIResource
	if err := query.Order("api_group,path,method").Offset((current - 1) * size).Limit(size).Find(&items).Error; err != nil {
		fail(c, 500, "INTERNAL", "query API resources failed")
		return
	}
	ok(c, page{Records: items, Current: current, Size: size, Total: total})
}
func (a *App) getAPIResource(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var item APIResource
	if err := a.dbFor(c).First(&item, id).Error; err != nil {
		notFoundOrInternal(c, err, "API resource")
		return
	}
	roleIDs := make([]uint, 0)
	if err := a.dbFor(c).Model(&RoleAPIResource{}).Where("api_resource_id = ?", id).Pluck("role_id", &roleIDs).Error; err != nil {
		fail(c, 500, "INTERNAL", "query API resource roles failed")
		return
	}
	ok(c, gin.H{"resource": item, "roleIds": roleIDs})
}
func (a *App) updateAPIResource(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var input struct {
		Name        string `json:"name" binding:"required"`
		Group       string `json:"group" binding:"required"`
		Description string `json:"description"`
		Lifecycle   string `json:"lifecycle" binding:"required"`
	}
	if !bind(c, &input) {
		return
	}
	if strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Group) == "" {
		fail(c, 400, "INVALID_API_METADATA", "API name and group are required")
		return
	}
	var item APIResource
	if err := a.dbFor(c).First(&item, id).Error; err != nil {
		notFoundOrInternal(c, err, "API resource")
		return
	}
	lifecycle := strings.ToUpper(input.Lifecycle)
	if item.AccessType != AccessPermissioned && lifecycle != item.Lifecycle {
		fail(c, 409, "IMMUTABLE_ACCESS", "only permissioned APIs have manageable lifecycle")
		return
	}
	if lifecycle != "ACTIVE" && lifecycle != "DISABLED" && lifecycle != "PENDING_REVIEW" && lifecycle != "OFFLINE" {
		fail(c, 400, "INVALID_LIFECYCLE", "invalid lifecycle")
		return
	}
	if item.AccessType == AccessPermissioned && lifecycle == "OFFLINE" {
		fail(c, 400, "INVALID_LIFECYCLE", "OFFLINE is controlled by runtime reconciliation")
		return
	}
	err := a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		if item.Lifecycle != lifecycle {
			if err := a.bumpUsersForAPI(tx, id); err != nil {
				return err
			}
		}
		// Keep historical role grants when disabling or returning an API to review;
		// the authorization snapshot only permits ACTIVE permissioned resources.
		return tx.Model(&item).Updates(map[string]any{"name": strings.TrimSpace(input.Name), "api_group": strings.TrimSpace(input.Group), "description": strings.TrimSpace(input.Description), "lifecycle": lifecycle}).Error
	})
	if err != nil {
		conflictOrBad(c, err)
		return
	}
	a.getAPIResource(c)
}
func (a *App) bumpUsersForAPI(db *gorm.DB, apiID uint) error {
	return db.Exec("UPDATE users SET auth_version = auth_version + 1 WHERE id IN (SELECT ur.user_id FROM user_roles ur JOIN role_api_resources rar ON rar.role_id = ur.role_id WHERE rar.api_resource_id = ?)", apiID).Error
}
func (a *App) runtimeAPIs(c *gin.Context) {
	items, _ := a.routeSnapshot()
	ok(c, items)
}

type reconcileChange struct {
	Kind    string       `json:"kind"`
	Runtime *APIResource `json:"runtime,omitempty"`
	Stored  *APIResource `json:"stored,omitempty"`
}

func (a *App) reconcilePreview(c *gin.Context) {
	changes, fingerprint, err := a.calculateReconcile(a.dbFor(c))
	if err != nil {
		fail(c, 500, "INTERNAL", "calculate API difference failed")
		return
	}
	grouped := gin.H{"added": []APIResource{}, "changed": []APIResource{}, "restored": []APIResource{}, "offline": []APIResource{}, "unclassified": []APIResource{}}
	for _, change := range changes {
		var item APIResource
		if change.Runtime != nil {
			item = *change.Runtime
		}
		if change.Stored != nil {
			if change.Runtime == nil {
				item = *change.Stored
			} else {
				item.ID = change.Stored.ID
				item.CreatedAt = change.Stored.CreatedAt
				item.UpdatedAt = change.Stored.UpdatedAt
			}
		}
		key := map[string]string{"ADDED": "added", "METADATA_CHANGED": "changed", "MOVED": "changed", "RESTORED": "restored", "OFFLINE": "offline"}[change.Kind]
		if item.AccessType == "UNCLASSIFIED" || key == "" {
			key = "unclassified"
		}
		grouped[key] = append(grouped[key].([]APIResource), item)
	}
	grouped["fingerprint"] = fingerprint
	ok(c, grouped)
}
func (a *App) calculateReconcile(db *gorm.DB) ([]reconcileChange, string, error) {
	runtimeItems, fingerprint := a.routeSnapshot()
	var stored []APIResource
	if err := db.Find(&stored).Error; err != nil {
		return nil, "", err
	}
	runtimeByKey := map[string]APIResource{}
	storedByKey := map[string]APIResource{}
	storedByCode := map[string]APIResource{}
	for _, item := range runtimeItems {
		runtimeByKey[item.Method+" "+item.Path] = item
	}
	for _, item := range stored {
		storedByKey[item.Method+" "+item.Path] = item
		if item.Code != "" {
			storedByCode[item.Code] = item
		}
	}
	matchedStoredIDs := map[uint]bool{}
	changes := []reconcileChange{}
	for key, item := range runtimeByKey {
		storedItem, exists := storedByKey[key]
		if !exists {
			if movedItem, moved := storedByCode[item.Code]; moved && !matchedStoredIDs[movedItem.ID] {
				matchedStoredIDs[movedItem.ID] = true
				copyRuntime, copyStored := item, movedItem
				changes = append(changes, reconcileChange{Kind: "MOVED", Runtime: &copyRuntime, Stored: &copyStored})
				continue
			}
			copyItem := item
			changes = append(changes, reconcileChange{Kind: "ADDED", Runtime: &copyItem})
			continue
		}
		matchedStoredIDs[storedItem.ID] = true
		if storedItem.Lifecycle == "OFFLINE" {
			copyRuntime, copyStored := item, storedItem
			changes = append(changes, reconcileChange{Kind: "RESTORED", Runtime: &copyRuntime, Stored: &copyStored})
		} else if storedItem.Fingerprint != item.Fingerprint {
			copyRuntime, copyStored := item, storedItem
			changes = append(changes, reconcileChange{Kind: "METADATA_CHANGED", Runtime: &copyRuntime, Stored: &copyStored})
		}
	}
	for _, item := range stored {
		if !matchedStoredIDs[item.ID] && item.Lifecycle != "OFFLINE" {
			copyItem := item
			changes = append(changes, reconcileChange{Kind: "OFFLINE", Stored: &copyItem})
		}
	}
	return changes, fingerprint, nil
}
func (a *App) reconcileAPIs(c *gin.Context) {
	var input struct {
		Fingerprint string `json:"fingerprint" binding:"required"`
	}
	if !bind(c, &input) {
		return
	}
	changes, fingerprint, err := a.calculateReconcile(a.dbFor(c))
	if err != nil {
		fail(c, 500, "INTERNAL", "calculate API difference failed")
		return
	}
	if input.Fingerprint != fingerprint {
		fail(c, http.StatusConflict, "SNAPSHOT_CHANGED", "runtime route snapshot changed; preview again")
		return
	}
	err = a.dbFor(c).Transaction(func(tx *gorm.DB) error {
		for _, change := range changes {
			if change.Stored != nil && (change.Kind == "OFFLINE" || change.Kind == "RESTORED" || change.Kind == "MOVED") {
				if err := a.bumpUsersForAPI(tx, change.Stored.ID); err != nil {
					return err
				}
			}
			switch change.Kind {
			case "ADDED":
				item := *change.Runtime
				item.Lifecycle = "PENDING_REVIEW"
				if item.AccessType != AccessPermissioned {
					item.Lifecycle = "ACTIVE"
				}
				if err := tx.Create(&item).Error; err != nil {
					return err
				}
			case "MOVED":
				item := change.Runtime
				updates := map[string]any{"method": item.Method, "path": item.Path, "access_type": item.AccessType, "handler": item.Handler, "fingerprint": item.Fingerprint, "lifecycle": "PENDING_REVIEW"}
				if item.AccessType != AccessPermissioned {
					updates["lifecycle"] = "ACTIVE"
				}
				if err := tx.Model(&APIResource{}).Where("id = ?", change.Stored.ID).Updates(updates).Error; err != nil {
					return err
				}
			case "RESTORED":
				item := change.Runtime
				updates := map[string]any{"code": item.Code, "name": item.Name, "api_group": item.Group, "description": item.Description, "access_type": item.AccessType, "handler": item.Handler, "fingerprint": item.Fingerprint, "lifecycle": "PENDING_REVIEW"}
				if item.AccessType != AccessPermissioned {
					updates["lifecycle"] = "ACTIVE"
				}
				if err := tx.Model(&APIResource{}).Where("id = ?", change.Stored.ID).Updates(updates).Error; err != nil {
					return err
				}
			case "METADATA_CHANGED":
				item := change.Runtime
				if err := tx.Model(&APIResource{}).Where("id = ?", change.Stored.ID).Updates(map[string]any{"code": item.Code, "name": item.Name, "api_group": item.Group, "description": item.Description, "access_type": item.AccessType, "handler": item.Handler, "fingerprint": item.Fingerprint}).Error; err != nil {
					return err
				}
			case "OFFLINE":
				if err := tx.Model(&APIResource{}).Where("id = ?", change.Stored.ID).Update("lifecycle", "OFFLINE").Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		fail(c, 500, "INTERNAL", "reconcile APIs failed")
		return
	}
	ok(c, gin.H{"fingerprint": fingerprint, "applied": len(changes)})
}
