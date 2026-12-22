package permission

import "testing"

func TestMergeRoleScopesAllWinsInsideTenant(t *testing.T) {
	scope := MergeRoleScopes(7, 3, 9, []RoleScope{
		{Type: ScopeSelf},
		{Type: ScopeAll},
	}, nil)
	if scope.Type != ScopeAll || scope.TenantID != 7 || scope.UserID != 3 {
		t.Fatalf("unexpected scope: %+v", scope)
	}
}

func TestMergeRoleScopesUnionsDeptAndSelf(t *testing.T) {
	children := map[uint64][]uint64{1: {2}, 2: {3}}
	scope := MergeRoleScopes(1, 8, 1, []RoleScope{
		{Type: ScopeDeptChild},
		{Type: ScopeCustom, DeptIDs: []uint64{9}},
		{Type: ScopeSelf},
	}, children)
	if !scope.IncludeSelf {
		t.Fatal("expected self access to be kept")
	}
	for _, id := range []uint64{1, 2, 3, 9} {
		if !scope.Allows(id, 0) {
			t.Fatalf("department %d should be allowed: %+v", id, scope.DeptIDs)
		}
	}
	if !scope.Allows(0, 8) {
		t.Fatal("self record should be allowed")
	}
	if scope.Allows(4, 99) {
		t.Fatal("unrelated record should be denied")
	}
}

func TestMergeRoleScopesUnknownDoesNotWiden(t *testing.T) {
	scope := MergeRoleScopes(1, 2, 5, []RoleScope{{Type: "NOPE"}}, nil)
	if scope.Type != ScopeSelf || scope.Allows(5, 9) {
		t.Fatalf("unknown scope widened access: %+v", scope)
	}
	if !scope.Allows(0, 2) {
		t.Fatal("self should remain visible")
	}
}
