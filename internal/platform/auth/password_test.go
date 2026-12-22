package auth

import "testing"

func TestHashAndCheckPassword(t *testing.T) {
	hashed, err := HashPassword("Admin@123456")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	if hashed == "Admin@123456" {
		t.Fatal("password must not be stored in plain text")
	}
	if !CheckPassword(hashed, "Admin@123456") {
		t.Fatal("expected password to match")
	}
	if CheckPassword(hashed, "wrong") {
		t.Fatal("expected wrong password to fail")
	}
}
