package system

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type departmentInput struct {
	ParentID *uint  `json:"parentId"`
	Name     string `json:"name" binding:"required"`
	Code     string `json:"code" binding:"required"`
	Leader   string `json:"leader"`
	Sort     int    `json:"sort"`
	Status   string `json:"status"`
}

func (a *App) listDepartments(c *gin.Context) {
	var items []Department
	query := a.db.Order("sort,id")
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Find(&items).Error; err != nil {
		fail(c, 500, "INTERNAL", "query departments failed")
		return
	}
	if c.DefaultQuery("tree", "true") == "true" {
		ok(c, departmentTree(items))
		return
	}
	ok(c, items)
}
func departmentTree(items []Department) []Department {
	byParent := map[uint][]Department{}
	roots := []Department{}
	for _, item := range items {
		if item.ParentID == nil {
			roots = append(roots, item)
		} else {
			byParent[*item.ParentID] = append(byParent[*item.ParentID], item)
		}
	}
	var fill func([]Department) []Department
	visiting := map[uint]bool{}
	fill = func(nodes []Department) []Department {
		result := make([]Department, 0, len(nodes))
		for i := range nodes {
			if visiting[nodes[i].ID] {
				continue
			}
			visiting[nodes[i].ID] = true
			nodes[i].Children = fill(byParent[nodes[i].ID])
			delete(visiting, nodes[i].ID)
			result = append(result, nodes[i])
		}
		return result
	}
	return fill(roots)
}
func (a *App) createDepartment(c *gin.Context) {
	var input departmentInput
	if !bind(c, &input) {
		return
	}
	status := normalizeStatus(input.Status)
	if status == "" {
		fail(c, 400, "INVALID_STATUS", "invalid status")
		return
	}
	item := Department{ParentID: input.ParentID, Name: strings.TrimSpace(input.Name), Code: strings.ToLower(strings.TrimSpace(input.Code)), Leader: strings.TrimSpace(input.Leader), Sort: input.Sort, Status: status}
	if err := a.validateDepartmentParent(a.dbFor(c), 0, input.ParentID); err != nil {
		fail(c, 400, "INVALID_PARENT", err.Error())
		return
	}
	if err := a.dbFor(c).Create(&item).Error; err != nil {
		conflictOrBad(c, err)
		return
	}
	created(c, item)
}
func (a *App) getDepartment(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var item Department
	if err := a.dbFor(c).First(&item, id).Error; err != nil {
		notFoundOrInternal(c, err, "department")
		return
	}
	ok(c, item)
}
func (a *App) updateDepartment(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var input departmentInput
	if !bind(c, &input) {
		return
	}
	if strings.TrimSpace(input.Name) == "" {
		fail(c, 400, "INVALID_NAME", "department name is required")
		return
	}
	if err := a.validateDepartmentParent(a.dbFor(c), id, input.ParentID); err != nil {
		fail(c, 400, "INVALID_PARENT", err.Error())
		return
	}
	status := normalizeStatus(input.Status)
	if status == "" {
		fail(c, 400, "INVALID_STATUS", "invalid status")
		return
	}
	result := a.dbFor(c).Model(&Department{}).Where("id = ?", id).Updates(map[string]any{"parent_id": input.ParentID, "name": strings.TrimSpace(input.Name), "leader": strings.TrimSpace(input.Leader), "sort": input.Sort, "status": status})
	if result.Error != nil || result.RowsAffected == 0 {
		notFoundOrInternal(c, result.Error, "department")
		return
	}
	a.getDepartment(c)
}
func (a *App) deleteDepartment(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	db := a.dbFor(c)
	var count int64
	db.Model(&Department{}).Where("parent_id = ?", id).Count(&count)
	if count > 0 {
		fail(c, 409, "DEPARTMENT_HAS_CHILDREN", "move or delete child departments first")
		return
	}
	db.Model(&User{}).Where("department_id = ?", id).Count(&count)
	if count > 0 {
		fail(c, 409, "DEPARTMENT_IN_USE", "department contains users")
		return
	}
	result := db.Delete(&Department{}, id)
	if result.Error != nil || result.RowsAffected == 0 {
		notFoundOrInternal(c, result.Error, "department")
		return
	}
	ok(c, gin.H{})
}
func (a *App) validateDepartmentParent(db *gorm.DB, id uint, parent *uint) error {
	if parent == nil {
		return nil
	}
	if *parent == id {
		return errors.New("department cannot be its own parent")
	}
	seen := map[uint]bool{id: true}
	cursor := parent
	for cursor != nil {
		if seen[*cursor] {
			return errors.New("department hierarchy cannot contain a cycle")
		}
		seen[*cursor] = true
		var item Department
		if err := db.First(&item, *cursor).Error; err != nil {
			return errors.New("parent department not found")
		}
		if item.Status != "ENABLED" {
			return errors.New("parent department is disabled")
		}
		cursor = item.ParentID
	}
	return nil
}

type menuInput struct {
	ParentID    *uint  `json:"parentId"`
	Type        string `json:"type" binding:"required"`
	Name        string `json:"name"`
	Title       string `json:"title" binding:"required"`
	Path        string `json:"path"`
	Component   string `json:"component"`
	Icon        string `json:"icon"`
	AuthMark    string `json:"authMark"`
	ExternalURL string `json:"externalUrl"`
	Link        string `json:"link"`
	Redirect    string `json:"redirect"`
	Sort        int    `json:"sort"`
	Hidden      bool   `json:"hidden"`
	KeepAlive   bool   `json:"keepAlive"`
	FixedTab    bool   `json:"fixedTab"`
	IsFullPage  bool   `json:"isFullPage"`
	TextBadge   string `json:"textBadge"`
	Status      string `json:"status"`
}

func (a *App) listMenus(c *gin.Context) {
	var items []Menu
	if err := a.db.Order("sort,id").Find(&items).Error; err != nil {
		fail(c, 500, "INTERNAL", "query menus failed")
		return
	}
	if c.DefaultQuery("tree", "true") == "true" {
		ok(c, menuTree(items))
		return
	}
	ok(c, items)
}
func menuTree(items []Menu) []Menu {
	byParent := map[uint][]Menu{}
	roots := []Menu{}
	for _, item := range items {
		if item.ParentID == nil {
			roots = append(roots, item)
		} else {
			byParent[*item.ParentID] = append(byParent[*item.ParentID], item)
		}
	}
	var fill func([]Menu) []Menu
	visiting := map[uint]bool{}
	fill = func(nodes []Menu) []Menu {
		result := make([]Menu, 0, len(nodes))
		for i := range nodes {
			if visiting[nodes[i].ID] {
				continue
			}
			visiting[nodes[i].ID] = true
			nodes[i].Children = fill(byParent[nodes[i].ID])
			delete(visiting, nodes[i].ID)
			result = append(result, nodes[i])
		}
		return result
	}
	return fill(roots)
}
func (a *App) createMenu(c *gin.Context) {
	var input menuInput
	if !bind(c, &input) {
		return
	}
	item, err := a.validatedMenu(a.dbFor(c), 0, input)
	if err != nil {
		fail(c, 400, "INVALID_MENU", err.Error())
		return
	}
	if err := a.dbFor(c).Create(&item).Error; err != nil {
		conflictOrBad(c, err)
		return
	}
	created(c, item)
}
func (a *App) getMenu(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var item Menu
	if err := a.dbFor(c).First(&item, id).Error; err != nil {
		notFoundOrInternal(c, err, "menu")
		return
	}
	ok(c, item)
}
func (a *App) updateMenu(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	input := menuInput{}
	if !bind(c, &input) {
		return
	}
	var existing Menu
	if err := a.dbFor(c).First(&existing, id).Error; err != nil {
		notFoundOrInternal(c, err, "menu")
		return
	}
	if strings.ToUpper(strings.TrimSpace(input.Type)) != existing.Type {
		fail(c, 409, "MENU_TYPE_IMMUTABLE", "menu type cannot be changed")
		return
	}
	item, err := a.validatedMenu(a.dbFor(c), id, input)
	if err != nil {
		fail(c, 400, "INVALID_MENU", err.Error())
		return
	}
	result := a.dbFor(c).Model(&Menu{}).Where("id = ?", id).Updates(map[string]any{"parent_id": item.ParentID, "type": item.Type, "name": item.Name, "title": item.Title, "path": item.Path, "path_key": item.PathKey, "component": item.Component, "icon": item.Icon, "auth_mark": item.AuthMark, "auth_key": item.AuthKey, "external_url": item.ExternalURL, "redirect": item.Redirect, "sort": item.Sort, "hidden": item.Hidden, "keep_alive": item.KeepAlive, "fixed_tab": item.FixedTab, "is_full_page": item.IsFullPage, "text_badge": item.TextBadge, "status": item.Status})
	if result.Error != nil || result.RowsAffected == 0 {
		notFoundOrInternal(c, result.Error, "menu")
		return
	}
	if err := a.bumpUsersForMenu(a.dbFor(c), id); err != nil {
		fail(c, 500, "AUTH_VERSION_UPDATE_FAILED", "could not invalidate affected users")
		return
	}
	a.getMenu(c)
}
func (a *App) deleteMenu(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	db := a.dbFor(c)
	var count int64
	db.Model(&Menu{}).Where("parent_id = ?", id).Count(&count)
	if count > 0 {
		fail(c, 409, "MENU_HAS_CHILDREN", "delete child menus first")
		return
	}
	var setting SystemSetting
	db.First(&setting, 1)
	if setting.DefaultHomeMenuID != nil && *setting.DefaultHomeMenuID == id {
		fail(c, 409, "MENU_IS_HOME", "change default home before deleting this menu")
		return
	}
	if err := a.bumpUsersForMenu(db, id); err != nil {
		fail(c, 500, "AUTH_VERSION_UPDATE_FAILED", "could not invalidate affected users")
		return
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("menu_id = ?", id).Delete(&RoleMenuPermission{}).Error; err != nil {
			return err
		}
		return tx.Delete(&Menu{}, id).Error
	})
	if err != nil {
		fail(c, 500, "INTERNAL", "delete menu failed")
		return
	}
	ok(c, gin.H{})
}
func (a *App) validatedMenu(db *gorm.DB, id uint, input menuInput) (Menu, error) {
	if input.ExternalURL == "" {
		input.ExternalURL = input.Link
	}
	kind := strings.ToUpper(strings.TrimSpace(input.Type))
	valid := map[string]bool{"DIRECTORY": true, "PAGE": true, "IFRAME": true, "EXTERNAL": true, "BUTTON": true}
	if !valid[kind] {
		return Menu{}, errors.New("invalid menu type")
	}
	status := normalizeStatus(input.Status)
	if status == "" {
		return Menu{}, errors.New("invalid status")
	}
	if input.ParentID != nil {
		if *input.ParentID == id {
			return Menu{}, errors.New("menu cannot be its own parent")
		}
		var parent Menu
		if err := db.First(&parent, *input.ParentID).Error; err != nil {
			return Menu{}, errors.New("parent menu not found")
		}
		if kind == "BUTTON" && parent.Type != "PAGE" {
			return Menu{}, errors.New("button must be a child of a page")
		}
		if parent.Type == "BUTTON" {
			return Menu{}, errors.New("button cannot contain children")
		}
		if a.menuHasAncestor(db, *input.ParentID, id) {
			return Menu{}, errors.New("menu hierarchy cannot contain a cycle")
		}
	} else if kind == "BUTTON" {
		return Menu{}, errors.New("button requires a page parent")
	}
	if kind == "PAGE" && strings.TrimSpace(input.Component) == "" {
		return Menu{}, errors.New("page component is required")
	}
	if kind != "BUTTON" && strings.TrimSpace(input.Path) == "" {
		return Menu{}, errors.New("menu path is required")
	}
	if kind == "PAGE" {
		if _, exists := a.components[strings.TrimSpace(input.Component)]; !exists {
			return Menu{}, errors.New("page component is not present in the component manifest")
		}
	}
	if kind == "BUTTON" && strings.TrimSpace(input.AuthMark) == "" {
		return Menu{}, errors.New("button authMark is required")
	}
	name := strings.TrimSpace(input.Name)
	if kind == "BUTTON" && name == "" {
		name = "Button_" + tokenHash(fmt.Sprintf("%d:%s", *input.ParentID, strings.TrimSpace(input.AuthMark)))[:16]
	}
	if kind != "BUTTON" && name == "" {
		return Menu{}, errors.New("menu name is required")
	}
	if (kind == "IFRAME" || kind == "EXTERNAL") && !strings.HasPrefix(input.ExternalURL, "https://") {
		return Menu{}, errors.New("external URL must use HTTPS")
	}
	item := Menu{ParentID: input.ParentID, Type: kind, Name: name, Title: strings.TrimSpace(input.Title), Path: strings.TrimSpace(input.Path), Component: strings.TrimSpace(input.Component), Icon: strings.TrimSpace(input.Icon), AuthMark: strings.TrimSpace(input.AuthMark), ExternalURL: strings.TrimSpace(input.ExternalURL), Redirect: strings.TrimSpace(input.Redirect), Sort: input.Sort, Hidden: input.Hidden, KeepAlive: input.KeepAlive, FixedTab: input.FixedTab, IsFullPage: input.IsFullPage, TextBadge: strings.TrimSpace(input.TextBadge), Status: status}
	_ = item.BeforeSave(nil)
	return item, nil
}
func (a *App) menuHasAncestor(db *gorm.DB, start, target uint) bool {
	if target == 0 {
		return false
	}
	cursor := start
	for cursor != 0 {
		if cursor == target {
			return true
		}
		var item Menu
		if db.First(&item, cursor).Error != nil || item.ParentID == nil {
			return false
		}
		cursor = *item.ParentID
	}
	return false
}
func (a *App) bumpUsersForMenu(db *gorm.DB, menuID uint) error {
	menuIDs := []uint{menuID}
	frontier := []uint{menuID}
	seen := map[uint]bool{menuID: true}
	for len(frontier) > 0 {
		var children []uint
		if err := db.Model(&Menu{}).Where("parent_id IN ?", frontier).Pluck("id", &children).Error; err != nil {
			return err
		}
		frontier = frontier[:0]
		for _, childID := range uniqueIDs(children) {
			if !seen[childID] {
				seen[childID] = true
				frontier = append(frontier, childID)
			}
		}
		menuIDs = append(menuIDs, frontier...)
	}
	return db.Exec("UPDATE users SET auth_version = auth_version + 1 WHERE id IN (SELECT ur.user_id FROM user_roles ur JOIN role_menu_permissions rmp ON rmp.role_id = ur.role_id WHERE rmp.menu_id IN ?)", uniqueIDs(menuIDs)).Error
}
func (a *App) menuComponents(c *gin.Context) {
	keys := make([]string, 0, len(a.components))
	for key := range a.components {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	items := make([]gin.H, 0, len(keys))
	for _, key := range keys {
		items = append(items, gin.H{"key": key, "source": a.components[key]})
	}
	c.Header("X-Component-Manifest-Version", "1")
	c.Header("X-Component-Manifest-Hash", a.componentManifestHash)
	ok(c, items)
}

func (a *App) myRoutes(c *gin.Context) {
	identity, _ := currentIdentity(c)
	db := a.dbFor(c)
	var menus []Menu
	if identity.IsSuper {
		db.Where("status = ?", "ENABLED").Order("sort,id").Find(&menus)
	} else {
		db.Table("menus").Joins("JOIN role_menu_permissions rmp ON rmp.menu_id = menus.id").Joins("JOIN user_roles ur ON ur.role_id = rmp.role_id").Joins("JOIN roles ON roles.id = ur.role_id").Where("ur.user_id = ? AND roles.status = ? AND menus.status = ?", identity.User.ID, "ENABLED", "ENABLED").Distinct().Order("menus.sort,menus.id").Find(&menus)
		var account Menu
		if err := db.Where("name = ? AND status = ?", "UserCenter", "ENABLED").First(&account).Error; err == nil {
			hasSystemPage := false
			for _, item := range menus {
				if item.Type != "BUTTON" && strings.HasPrefix(item.Path, "/system/") {
					hasSystemPage = true
					break
				}
			}
			if !hasSystemPage {
				// A top-level hidden PAGE is wrapped by Art Design Pro's Layout and avoids
				// exposing an otherwise empty "系统管理" directory to ordinary users.
				account.ParentID = nil
			}
			menus = append(menus, account)
		}
		if hasParentedMenu(menus) {
			menus = a.addMenuAncestors(menus)
		}
	}
	routes := buildArtRoutes(menus)
	ok(c, routes)
}

func hasParentedMenu(items []Menu) bool {
	for _, item := range items {
		if item.ParentID != nil {
			return true
		}
	}
	return false
}

func (a *App) addMenuAncestors(items []Menu) []Menu {
	original := map[uint]Menu{}
	cache := map[uint]Menu{}
	for _, item := range items {
		original[item.ID] = item
		cache[item.ID] = item
	}
	allowed := map[uint]Menu{}
	for _, item := range items {
		// A button never grants its page implicitly; the parent PAGE must itself
		// be part of the role permission facts.
		if item.Type == "BUTTON" {
			if item.ParentID == nil {
				continue
			}
			parent, exists := original[*item.ParentID]
			if !exists || parent.Type != "PAGE" {
				continue
			}
		}
		chain := []Menu{item}
		parentID := item.ParentID
		valid := true
		visited := map[uint]bool{item.ID: true}
		for parentID != nil {
			if visited[*parentID] {
				valid = false
				break
			}
			visited[*parentID] = true
			parent, exists := cache[*parentID]
			if !exists {
				if err := a.db.First(&parent, *parentID).Error; err != nil {
					valid = false
					break
				}
				cache[parent.ID] = parent
			}
			if parent.Status != "ENABLED" || parent.Type == "BUTTON" {
				valid = false
				break
			}
			chain = append(chain, parent)
			parentID = parent.ParentID
		}
		if valid {
			for _, member := range chain {
				allowed[member.ID] = member
			}
		}
	}
	items = items[:0]
	for _, item := range allowed {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Sort == items[j].Sort {
			return items[i].ID < items[j].ID
		}
		return items[i].Sort < items[j].Sort
	})
	return items
}
func buildArtRoutes(items []Menu) []gin.H {
	buttons := map[uint][]gin.H{}
	visible := []Menu{}
	for _, item := range items {
		if item.Type == "BUTTON" && item.ParentID != nil {
			buttons[*item.ParentID] = append(buttons[*item.ParentID], gin.H{"title": item.Title, "authMark": item.AuthMark})
		} else {
			visible = append(visible, item)
		}
	}
	children := map[uint][]Menu{}
	roots := []Menu{}
	ids := map[uint]bool{}
	for _, item := range visible {
		ids[item.ID] = true
	}
	for _, item := range visible {
		if item.ParentID == nil || !ids[*item.ParentID] {
			roots = append(roots, item)
		} else {
			children[*item.ParentID] = append(children[*item.ParentID], item)
		}
	}
	var collectDirectoryLandings func(uint, map[string]bool) string
	collectDirectoryLandings = func(parentID uint, paths map[string]bool) string {
		first := ""
		for _, child := range children[parentID] {
			if child.Hidden && !child.IsFullPage {
				continue
			}
			switch child.Type {
			case "PAGE", "IFRAME":
				paths[child.Path] = true
				if first == "" {
					first = child.Path
				}
			case "DIRECTORY":
				nestedFirst := collectDirectoryLandings(child.ID, paths)
				if nestedFirst != "" {
					paths[child.Path] = true
					if first == "" {
						first = nestedFirst
					}
				}
			}
		}
		return first
	}
	resolveDirectoryRedirect := func(item Menu) string {
		paths := map[string]bool{}
		fallback := collectDirectoryLandings(item.ID, paths)
		if item.Redirect != "" && paths[item.Redirect] {
			return item.Redirect
		}
		return fallback
	}
	var convert func(Menu, *Menu) (gin.H, bool)
	convert = func(item Menu, parent *Menu) (gin.H, bool) {
		meta := gin.H{"title": item.Title, "icon": item.Icon, "isHide": item.Hidden, "keepAlive": item.KeepAlive, "fixedTab": item.FixedTab, "isFullPage": item.IsFullPage, "authList": buttons[item.ID]}
		if item.TextBadge != "" {
			meta["showTextBadge"] = item.TextBadge
		}
		if item.Type == "IFRAME" {
			meta["link"] = item.ExternalURL
			meta["isIframe"] = true
		}
		if item.Type == "EXTERNAL" {
			meta["link"] = item.ExternalURL
		}
		component := item.Component
		if item.Type == "DIRECTORY" {
			if item.ParentID == nil {
				component = "/index/index"
			} else {
				component = ""
			}
		}
		path := item.Path
		if parent != nil && !(item.Type == "IFRAME" && strings.HasPrefix(path, "/outside/iframe/")) {
			parentPrefix := strings.TrimSuffix(parent.Path, "/") + "/"
			if strings.HasPrefix(path, parentPrefix) {
				path = strings.TrimPrefix(path, parentPrefix)
			} else {
				path = strings.TrimPrefix(path, "/")
			}
		}
		route := gin.H{"name": item.Name, "path": path, "component": component, "meta": meta}
		if item.Type != "DIRECTORY" && item.Redirect != "" {
			route["redirect"] = item.Redirect
		}
		nodes := children[item.ID]
		if len(nodes) > 0 {
			list := make([]gin.H, 0, len(nodes))
			for _, node := range nodes {
				if child, include := convert(node, &item); include {
					list = append(list, child)
				}
			}
			if len(list) > 0 {
				route["children"] = list
			}
		}
		if item.Type == "DIRECTORY" {
			if _, exists := route["children"]; !exists {
				return nil, false
			}
			if redirect := resolveDirectoryRedirect(item); redirect != "" {
				route["redirect"] = redirect
			}
		}
		return route, true
	}
	result := make([]gin.H, 0, len(roots))
	for _, item := range roots {
		if route, include := convert(item, nil); include {
			result = append(result, route)
		}
	}
	return result
}

func (a *App) listLogs(c *gin.Context) {
	current, size := pagination(c)
	query := a.db.Model(&OperationLog{})
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		pattern := "%" + keyword + "%"
		if strings.EqualFold(keyword, "UPDATE") {
			query = query.Where("method IN ?", []string{"PUT", "PATCH"})
		} else if method := map[string]string{"CREATE": "POST", "DELETE": "DELETE", "READ": "GET"}[strings.ToUpper(keyword)]; method != "" {
			query = query.Where("method = ?", method)
		} else {
			query = query.Where("username LIKE ? OR method LIKE ? OR path LIKE ? OR request_id LIKE ? OR detail LIKE ?", pattern, pattern, pattern, pattern, pattern)
		}
	}
	if success := c.Query("success"); success == "true" {
		query = query.Where("status_code >= ? AND status_code < ?", 200, 400)
	} else if success == "false" {
		query = query.Where("status_code < ? OR status_code >= ?", 200, 400)
	}
	if username := c.Query("username"); username != "" {
		query = query.Where("username = ?", username)
	}
	if method := c.Query("method"); method != "" {
		query = query.Where("method = ?", strings.ToUpper(method))
	}
	if path := c.Query("path"); path != "" {
		query = query.Where("path LIKE ?", "%"+path+"%")
	}
	if startRaw := strings.TrimSpace(c.Query("startTime")); startRaw != "" {
		if parsed, ok := parseLogTimeBound(startRaw, false); ok {
			query = query.Where("created_at >= ?", parsed)
		}
	}
	if endRaw := strings.TrimSpace(c.Query("endTime")); endRaw != "" {
		if parsed, ok := parseLogTimeBound(endRaw, true); ok {
			query = query.Where("created_at <= ?", parsed)
		}
	}
	var total int64
	query.Count(&total)
	var items []OperationLog
	if err := query.Order("id DESC").Offset((current - 1) * size).Limit(size).Find(&items).Error; err != nil {
		fail(c, 500, "INTERNAL", "query logs failed")
		return
	}
	records := make([]gin.H, 0, len(items))
	for _, item := range items {
		records = append(records, operationLogDTO(item))
	}
	ok(c, page{Records: records, Current: current, Size: size, Total: total})
}
func (a *App) getLog(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var item OperationLog
	if err := a.db.First(&item, id).Error; err != nil {
		notFoundOrInternal(c, err, "operation log")
		return
	}
	ok(c, operationLogDTO(item))
}

func operationLogDTO(item OperationLog) gin.H {
	action := map[string]string{"POST": "CREATE", "PUT": "UPDATE", "PATCH": "UPDATE", "DELETE": "DELETE", "GET": "READ"}[item.Method]
	return gin.H{"id": item.ID, "requestId": item.RequestID, "actorId": item.UserID, "actorName": item.Username, "method": item.Method, "path": item.Path, "action": action, "resource": item.Path, "statusCode": item.StatusCode, "success": item.Result == "SUCCESS", "result": item.Result, "error": item.ErrorKey, "detail": item.Detail, "durationMs": item.DurationMS, "ip": item.IPAddress, "userAgent": item.UserAgent, "createdAt": item.CreatedAt}
}
func (a *App) purgeLogs(c *gin.Context) {
	if c.Query("confirm") != "PURGE" {
		fail(c, 400, "PURGE_CONFIRMATION_REQUIRED", "confirm=PURGE is required")
		return
	}
	before, err := time.Parse(time.RFC3339, c.Query("before"))
	if err != nil {
		fail(c, 400, "INVALID_ARGUMENT", "before must be RFC3339")
		return
	}
	result := a.dbFor(c).Where("created_at < ?", before.UTC()).Delete(&OperationLog{})
	if result.Error != nil {
		fail(c, 500, "INTERNAL", "purge logs failed")
		return
	}
	ok(c, gin.H{"deleted": result.RowsAffected})
}

func sortMenus(items []Menu) {
	sort.Slice(items, func(i, j int) bool { return items[i].Sort < items[j].Sort })
}

func parseLogTimeBound(value string, endOfDay bool) (time.Time, bool) {
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed.UTC(), true
	}
	if parsed, err := time.Parse("2006-01-02", value); err == nil {
		if endOfDay {
			parsed = parsed.Add(24*time.Hour - time.Nanosecond)
		}
		return parsed.UTC(), true
	}
	return time.Time{}, false
}

var _ = fmt.Sprintf
var _ = http.StatusOK
var _ = gorm.ErrRecordNotFound
