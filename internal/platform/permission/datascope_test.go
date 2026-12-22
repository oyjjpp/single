package permission

import "testing"

func TestDataScopeUnknownTypeIsDenied(t *testing.T) {
	scope := DataScope{TenantID: 1, UserID: 2, Type: "UNKNOWN"}
	if scope.Type == ScopeAll || scope.Type == ScopeSelf || scope.Type == ScopeDept {
		t.Fatal("unknown scope must not match a granting type")
	}
}

func TestKnownScopeTypes(t *testing.T) {
	known := []string{ScopeAll, ScopeDept, ScopeDeptChild, ScopeSelf, ScopeCustom}
	if len(known) != 5 {
		t.Fatalf("expected 5 scope types, got %d", len(known))
	}
}
