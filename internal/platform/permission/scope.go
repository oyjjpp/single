package permission

import "slices"

// RoleScope is one role's data-permission configuration before merging.
type RoleScope struct {
	Type    string
	DeptIDs []uint64
}

// DescendantIDs returns root and every child department.
func DescendantIDs(root uint64, children map[uint64][]uint64) []uint64 {
	if root == 0 {
		return nil
	}
	var ids []uint64
	var walk func(uint64)
	walk = func(id uint64) {
		ids = append(ids, id)
		for _, child := range children[id] {
			walk(child)
		}
	}
	walk(root)
	return ids
}

// MergeRoleScopes unions role ranges inside one tenant.
// Any ALL wins. Unknown or missing scopes do not widen access.
func MergeRoleScopes(tenantID, userID, userDeptID uint64, roles []RoleScope, children map[uint64][]uint64) DataScope {
	scope := DataScope{TenantID: tenantID, UserID: userID, Type: ScopeSelf, IncludeSelf: true}
	if len(roles) == 0 {
		return scope
	}

	deptSet := map[uint64]struct{}{}
	includeSelf := false
	for _, role := range roles {
		switch role.Type {
		case ScopeAll:
			return DataScope{TenantID: tenantID, UserID: userID, Type: ScopeAll}
		case ScopeSelf:
			includeSelf = true
		case ScopeDept:
			if userDeptID != 0 {
				deptSet[userDeptID] = struct{}{}
			}
		case ScopeDeptChild:
			for _, id := range DescendantIDs(userDeptID, children) {
				deptSet[id] = struct{}{}
			}
		case ScopeCustom:
			for _, id := range role.DeptIDs {
				if id != 0 {
					deptSet[id] = struct{}{}
				}
			}
		default:
			includeSelf = true
		}
	}

	scope.IncludeSelf = includeSelf
	if len(deptSet) == 0 {
		scope.Type = ScopeSelf
		scope.IncludeSelf = true
		return scope
	}

	scope.DeptIDs = make([]uint64, 0, len(deptSet))
	for id := range deptSet {
		scope.DeptIDs = append(scope.DeptIDs, id)
	}
	slices.Sort(scope.DeptIDs)
	scope.Type = ScopeCustom
	return scope
}

// Allows reports whether a record is inside the resolved scope.
func (s DataScope) Allows(deptID, recordUserID uint64) bool {
	if s.Type == ScopeAll {
		return true
	}
	if s.IncludeSelf && recordUserID != 0 && recordUserID == s.UserID {
		return true
	}
	if deptID == 0 {
		return false
	}
	return slices.Contains(s.DeptIDs, deptID)
}
