package auth

import "github.com/gin-gonic/gin"

const principalKey = "principal"

// Principal is the authenticated identity extracted from a verified token.
type Principal struct {
	UserID    uint64
	TenantID  uint64
	Username  string
	SessionID string
	IsSuper   bool
	DeptID    uint64
}

func SetPrincipal(c *gin.Context, p Principal) {
	c.Set(principalKey, p)
}

func GetPrincipal(c *gin.Context) (Principal, bool) {
	value, ok := c.Get(principalKey)
	if !ok {
		return Principal{}, false
	}
	principal, ok := value.(Principal)
	return principal, ok
}
