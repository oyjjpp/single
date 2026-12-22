package tenant

import (
	"context"

	"admin-system/internal/platform/auth"
)

type ctxKey struct{}

// Info is the trusted tenant scope derived from authentication.
type Info struct {
	TenantID uint64
	UserID   uint64
	DeptID   uint64
	IsSuper  bool
}

func WithInfo(ctx context.Context, info Info) context.Context {
	return context.WithValue(ctx, ctxKey{}, info)
}

func FromContext(ctx context.Context) (Info, bool) {
	info, ok := ctx.Value(ctxKey{}).(Info)
	return info, ok
}

func FromPrincipal(p auth.Principal) Info {
	return Info{
		TenantID: p.TenantID,
		UserID:   p.UserID,
		DeptID:   p.DeptID,
		IsSuper:  p.IsSuper,
	}
}
