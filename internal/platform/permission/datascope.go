package permission

import "gorm.io/gorm"

const (
	ScopeAll       = "ALL"
	ScopeDept      = "DEPT"
	ScopeDeptChild = "DEPT_CHILD"
	ScopeSelf      = "SELF"
	ScopeCustom    = "CUSTOM"
)

// DataScope is the resolved query range for the current user.
type DataScope struct {
	TenantID uint64
	UserID   uint64
	Type     string
	DeptIDs  []uint64
}

// ApplyDataScope always enforces tenant isolation first, then applies the data range.
func ApplyDataScope(db *gorm.DB, scope DataScope) *gorm.DB {
	db = db.Where("tenant_id = ?", scope.TenantID)

	switch scope.Type {
	case ScopeAll:
		return db
	case ScopeSelf:
		return db.Where("create_by = ?", scope.UserID)
	case ScopeDept, ScopeDeptChild, ScopeCustom:
		if len(scope.DeptIDs) == 0 {
			return db.Where("1 = 0")
		}
		return db.Where("dept_id IN ?", scope.DeptIDs)
	default:
		return db.Where("1 = 0")
	}
}
