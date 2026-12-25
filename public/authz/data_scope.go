// Package authz provides opt-in query restrictions for department-owned data.
// Features must explicitly apply a scope because not every entity has the same
// owner or department semantics.
package authz

import (
	"fmt"

	"gorm.io/gorm"
)

const (
	ScopeAll                   = "ALL"
	ScopeDepartmentAndChildren = "DEPARTMENT_AND_CHILDREN"
	ScopeDepartment            = "DEPARTMENT"
	ScopeSelf                  = "SELF"
)

type Subject struct {
	UserID       uint
	DepartmentID *uint
	IsSuper      bool
	RoleScopes   []string
}

// EffectiveScope returns the widest scope granted by any enabled role.
func EffectiveScope(subject Subject) string {
	if subject.IsSuper {
		return ScopeAll
	}
	best := ScopeSelf
	priority := map[string]int{ScopeSelf: 1, ScopeDepartment: 2, ScopeDepartmentAndChildren: 3, ScopeAll: 4}
	for _, scope := range subject.RoleScopes {
		if priority[scope] > priority[best] {
			best = scope
		}
	}
	return best
}

// Apply filters a query using fixed, code-owned column names. departmentColumn
// and ownerColumn must be supplied by the feature, not by request input.
func Apply(db *gorm.DB, subject Subject, departmentColumn, ownerColumn string) (*gorm.DB, error) {
	switch EffectiveScope(subject) {
	case ScopeAll:
		return db, nil
	case ScopeSelf:
		return db.Where(ownerColumn+" = ?", subject.UserID), nil
	case ScopeDepartment, ScopeDepartmentAndChildren:
		if subject.DepartmentID == nil {
			return db.Where("1 = 0"), nil
		}
		ids, err := departmentIDs(db, *subject.DepartmentID, EffectiveScope(subject) == ScopeDepartmentAndChildren)
		if err != nil {
			return nil, err
		}
		return db.Where(departmentColumn+" IN ?", ids), nil
	default:
		return nil, fmt.Errorf("unsupported data scope")
	}
}

func departmentIDs(db *gorm.DB, root uint, includeChildren bool) ([]uint, error) {
	ids := []uint{root}
	if !includeChildren {
		return ids, nil
	}
	visited := map[uint]bool{root: true}
	frontier := []uint{root}
	for len(frontier) > 0 {
		var children []uint
		departmentQuery := db.Session(&gorm.Session{NewDB: true}).Table("departments")
		if err := departmentQuery.Where("parent_id IN ?", frontier).Pluck("id", &children).Error; err != nil {
			return nil, err
		}
		next := make([]uint, 0, len(children))
		for _, child := range children {
			if !visited[child] {
				visited[child] = true
				next = append(next, child)
				ids = append(ids, child)
			}
		}
		frontier = next
	}
	return ids, nil
}
