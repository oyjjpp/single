package permission

import "testing"

func TestNormalizeAPIPath(t *testing.T) {
	got := NormalizeAPIPath("/api/v1/admin/users/12/status")
	if got != "/api/v1/admin/users/:id/status" {
		t.Fatalf("got %s", got)
	}
	if NormalizeAPIPath("/api/v1/admin/menus/all") != "/api/v1/admin/menus/all" {
		t.Fatal("non-numeric segments must stay unchanged")
	}
}
