package captcha

import (
	"context"
	"testing"
	"time"

	"admin-system/internal/platform/cache"
)

func TestIssueAndVerify(t *testing.T) {
	store := cache.NewMemory()
	svc := NewService(store, true, time.Minute)
	challenge, err := svc.Issue(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if challenge.CaptchaID == "" || challenge.Image == "" || !challenge.Enabled {
		t.Fatalf("unexpected challenge: %+v", challenge)
	}
	code, err := store.Get(context.Background(), Key(challenge.CaptchaID))
	if err != nil {
		t.Fatal(err)
	}
	if !svc.Verify(context.Background(), challenge.CaptchaID, code) {
		t.Fatal("expected captcha to verify")
	}
	if svc.Verify(context.Background(), challenge.CaptchaID, code) {
		t.Fatal("captcha should be one-time")
	}
}

func TestDisabledCaptchaAlwaysPasses(t *testing.T) {
	svc := NewService(cache.NewMemory(), false, time.Minute)
	if !svc.Verify(context.Background(), "", "") {
		t.Fatal("disabled captcha should pass")
	}
}
