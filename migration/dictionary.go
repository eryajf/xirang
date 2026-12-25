package migration

import (
	"errors"

	"gorm.io/gorm"
)

func ensureDictionaryMenu(db *gorm.DB) error {
	var systemMenu Menu
	if err := db.Where("name = ?", "System").First(&systemMenu).Error; err != nil {
		return err
	}
	var page Menu
	if err := db.Where("name = ?", "SystemDictionary").First(&page).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		page = Menu{ParentID: &systemMenu.ID, Type: "PAGE", Name: "SystemDictionary", Title: "字典管理", Path: "/system/dictionary", Component: "/system/dictionary", Icon: "ri:book-2-line", Sort: 75, Status: "ENABLED"}
		if err := db.Create(&page).Error; err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if page.Icon == "" {
		if err := db.Model(&page).Update("icon", "ri:book-2-line").Error; err != nil {
			return err
		}
	}
	for index, action := range []string{"create", "update", "delete"} {
		name := "SystemDictionary" + action
		var button Menu
		if err := db.Where("name = ?", name).First(&button).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			button = Menu{ParentID: &page.ID, Type: "BUTTON", Name: name, Title: buttonActionTitle(action), AuthMark: "dictionary:" + action, Sort: (index + 1) * 10, Status: "ENABLED"}
			if err := db.Create(&button).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	return nil
}

// ensureSystemMenuIcons backfills only missing icons, preserving any icon that
// an administrator explicitly customized through the menu-management page.
func ensureSystemMenuIcons(db *gorm.DB) error {
	icons := map[string]string{
		"SystemUser":       "ri:user-3-line",
		"SystemRole":       "ri:shield-user-line",
		"SystemDepartment": "ri:organization-chart",
		"SystemMenu":       "ri:menu-line",
		"SystemAPI":        "ri:code-box-line",
		"SystemLog":        "ri:file-list-3-line",
		"SystemSettings":   "ri:settings-4-line",
		"UserCenter":       "ri:user-line",
		"SystemDictionary": "ri:book-2-line",
		"SystemFile":       "ri:folder-3-line",
	}
	for name, icon := range icons {
		if err := db.Model(&Menu{}).Where("name = ? AND (icon = '' OR icon IS NULL)", name).Update("icon", icon).Error; err != nil {
			return err
		}
	}
	return nil
}
