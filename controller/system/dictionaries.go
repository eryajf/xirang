package system

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
)

type dictionaryTypeInput struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type dictionaryItemInput struct {
	Label       string `json:"label"`
	Value       string `json:"value"`
	Description string `json:"description"`
	Sort        int    `json:"sort"`
	Status      string `json:"status"`
}

// getDictionaryByCode is the read contract used by business modules. It only
// exposes enabled types and enabled items, so callers never need dictionary
// administration permissions.
func (a *App) getDictionaryByCode(c *gin.Context) {
	code := strings.TrimSpace(c.Param("code"))
	var typ DictionaryType
	if err := a.dbFor(c).Where("code = ? AND status = ?", code, "ENABLED").First(&typ).Error; err != nil {
		notFoundOrInternal(c, err, "dictionary")
		return
	}
	var items []DictionaryItem
	if err := a.dbFor(c).Where("type_id = ? AND status = ?", typ.ID, "ENABLED").Order("sort ASC, id ASC").Find(&items).Error; err != nil {
		fail(c, 500, "INTERNAL", "query dictionary items failed")
		return
	}
	ok(c, gin.H{"type": typ, "items": items})
}

func (a *App) listDictionaryTypes(c *gin.Context) {
	current, size := pagination(c)
	query := a.dbFor(c).Model(&DictionaryType{})
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		query = query.Where("code LIKE ? OR name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		fail(c, 500, "INTERNAL", "query dictionary types failed")
		return
	}
	var values []DictionaryType
	if err := query.Order("id DESC").Offset((current - 1) * size).Limit(size).Find(&values).Error; err != nil {
		fail(c, 500, "INTERNAL", "query dictionary types failed")
		return
	}
	ok(c, page{Records: values, Current: current, Size: size, Total: total})
}

func (a *App) createDictionaryType(c *gin.Context) {
	var input dictionaryTypeInput
	if !bind(c, &input) {
		return
	}
	value, err := newDictionaryType(input)
	if err != nil {
		fail(c, 400, "INVALID_DICTIONARY_TYPE", err.Error())
		return
	}
	if err := a.dbFor(c).Create(&value).Error; err != nil {
		conflictOrBad(c, err)
		return
	}
	created(c, value)
}

func (a *App) updateDictionaryType(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var input dictionaryTypeInput
	if !bind(c, &input) {
		return
	}
	value, err := newDictionaryType(input)
	if err != nil {
		fail(c, 400, "INVALID_DICTIONARY_TYPE", err.Error())
		return
	}
	var existing DictionaryType
	if err := a.dbFor(c).First(&existing, id).Error; err != nil {
		notFoundOrInternal(c, err, "dictionary type")
		return
	}
	if err := a.dbFor(c).Model(&existing).Updates(map[string]any{"code": value.Code, "name": value.Name, "description": value.Description, "status": value.Status}).Error; err != nil {
		conflictOrBad(c, err)
		return
	}
	existing.Code, existing.Name, existing.Description, existing.Status = value.Code, value.Name, value.Description, value.Status
	ok(c, existing)
}

func (a *App) deleteDictionaryType(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var count int64
	if err := a.dbFor(c).Model(&DictionaryItem{}).Where("type_id = ?", id).Count(&count).Error; err != nil {
		fail(c, 500, "INTERNAL", "query dictionary items failed")
		return
	}
	if count > 0 {
		fail(c, 409, "DICTIONARY_TYPE_IN_USE", "delete dictionary items first")
		return
	}
	result := a.dbFor(c).Delete(&DictionaryType{}, id)
	if result.Error != nil {
		fail(c, 500, "INTERNAL", "delete dictionary type failed")
		return
	}
	if result.RowsAffected == 0 {
		fail(c, 404, "NOT_FOUND", "dictionary type not found")
		return
	}
	ok(c, gin.H{"id": id})
}

func (a *App) listDictionaryItems(c *gin.Context) {
	typeID, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var values []DictionaryItem
	if err := a.dbFor(c).Where("type_id = ?", typeID).Order("sort ASC, id ASC").Find(&values).Error; err != nil {
		fail(c, 500, "INTERNAL", "query dictionary items failed")
		return
	}
	ok(c, values)
}

func (a *App) createDictionaryItem(c *gin.Context) {
	typeID, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var input dictionaryItemInput
	if !bind(c, &input) {
		return
	}
	value, err := newDictionaryItem(typeID, input)
	if err != nil {
		fail(c, 400, "INVALID_DICTIONARY_ITEM", err.Error())
		return
	}
	var typ DictionaryType
	if err := a.dbFor(c).First(&typ, typeID).Error; err != nil {
		notFoundOrInternal(c, err, "dictionary type")
		return
	}
	if err := a.dbFor(c).Create(&value).Error; err != nil {
		conflictOrBad(c, err)
		return
	}
	created(c, value)
}

func (a *App) updateDictionaryItem(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	var input dictionaryItemInput
	if !bind(c, &input) {
		return
	}
	var existing DictionaryItem
	if err := a.dbFor(c).First(&existing, id).Error; err != nil {
		notFoundOrInternal(c, err, "dictionary item")
		return
	}
	value, err := newDictionaryItem(existing.TypeID, input)
	if err != nil {
		fail(c, 400, "INVALID_DICTIONARY_ITEM", err.Error())
		return
	}
	if err := a.dbFor(c).Model(&existing).Updates(map[string]any{"label": value.Label, "value": value.Value, "description": value.Description, "sort": value.Sort, "status": value.Status}).Error; err != nil {
		conflictOrBad(c, err)
		return
	}
	existing.Label, existing.Value, existing.Description, existing.Sort, existing.Status = value.Label, value.Value, value.Description, value.Sort, value.Status
	ok(c, existing)
}

func (a *App) deleteDictionaryItem(c *gin.Context) {
	id, okID := uintParam(c, "id")
	if !okID {
		return
	}
	result := a.dbFor(c).Delete(&DictionaryItem{}, id)
	if result.Error != nil {
		fail(c, 500, "INTERNAL", "delete dictionary item failed")
		return
	}
	if result.RowsAffected == 0 {
		fail(c, 404, "NOT_FOUND", "dictionary item not found")
		return
	}
	ok(c, gin.H{"id": id})
}

func newDictionaryType(input dictionaryTypeInput) (DictionaryType, error) {
	code, name, status := strings.ToLower(strings.TrimSpace(input.Code)), strings.TrimSpace(input.Name), normalizeStatus(input.Status)
	if code == "" || len(code) > 64 || name == "" || status == "" {
		return DictionaryType{}, errors.New("code, name and valid status are required")
	}
	return DictionaryType{Code: code, Name: name, Description: strings.TrimSpace(input.Description), Status: status}, nil
}

func newDictionaryItem(typeID uint, input dictionaryItemInput) (DictionaryItem, error) {
	label, value, status := strings.TrimSpace(input.Label), strings.TrimSpace(input.Value), normalizeStatus(input.Status)
	if label == "" || value == "" || len(value) > 128 || status == "" {
		return DictionaryItem{}, errors.New("label, value and valid status are required")
	}
	return DictionaryItem{TypeID: typeID, Label: label, Value: value, Description: strings.TrimSpace(input.Description), Sort: input.Sort, Status: status}, nil
}
