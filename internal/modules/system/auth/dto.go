package auth

type LoginRequest struct {
	TenantCode string `json:"tenantCode"`
	Username   string `json:"username" binding:"required"`
	Password   string `json:"password" binding:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

type TokenResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    int64  `json:"expiresIn"`
}

type ProfileResponse struct {
	ID       uint64 `json:"id"`
	TenantID uint64 `json:"tenantId"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	IsSuper  bool   `json:"isSuper"`
}
