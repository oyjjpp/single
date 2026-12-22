package onlinesession

type ListQuery struct {
	Page     int
	PageSize int
	Keyword  string
}

type Item struct {
	SessionID string `json:"sessionId"`
	UserID    uint64 `json:"userId"`
	Username  string `json:"username"`
	IP        string `json:"ip"`
	UserAgent string `json:"userAgent"`
	LoginAt   string `json:"loginAt"`
	ExpiresIn int64  `json:"expiresIn"`
	Current   bool   `json:"current"`
}
