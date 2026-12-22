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
	TenantID    uint64
	UserID      uint64
	Type        string
	DeptIDs     []uint64
	IncludeSelf bool
}

// ApplyDataScope filters business rows by tenant, department and creator.
func ApplyDataScope(db *gorm.DB, scope DataScope) *gorm.DB {
	return ApplyDataScopeColumns(db, scope, "dept_id", "create_by")
}

// ApplyDataScopeColumns applies the same rules with explicit column names.
func ApplyDataScopeColumns(db *gorm.DB, scope DataScope, deptColumn, selfColumn string) *gorm.DB {
	db = db.Where("tenant_id = ?", scope.TenantID)
	if scope.Type == ScopeAll {
		return db
	}

	hasDept := len(scope.DeptIDs) > 0
	switch {
	case scope.IncludeSelf && hasDept:
		return db.Where(deptColumn+" IN ? OR "+selfColumn+" = ?", scope.DeptIDs, scope.UserID)
	case scope.IncludeSelf:
		return db.Where(selfColumn+" = ?", scope.UserID)
	case hasDept:
		return db.Where(deptColumn+" IN ?", scope.DeptIDs)
	default:
		return db.Where("1 = 0")
	}
}
