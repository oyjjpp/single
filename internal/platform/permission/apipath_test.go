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
	if NormalizeAPIPath("/api/v1/admin/users/12/password") != "/api/v1/admin/users/:id/password" {
		t.Fatal("password reset path should normalize user id")
	}
	got = NormalizeAPIPath("/api/v1/admin/sessions/9/0123456789abcdef0123456789abcdef")
	if got != "/api/v1/admin/sessions/:id/:id" {
		t.Fatalf("session path = %s", got)
	}
}
