package user

type ListQuery struct {
	Page     int
	PageSize int
	Keyword  string
	Status   *int8
}

type SaveRequest struct {
	Username string   `json:"username"`
	Password string   `json:"password"`
	Nickname string   `json:"nickname"`
	Mobile   string   `json:"mobile"`
	Email    string   `json:"email"`
	DeptID   uint64   `json:"deptId"`
	Status   *int8    `json:"status"`
	RoleIDs  []uint64 `json:"roleIds"`
}

type StatusRequest struct {
	Status int8 `json:"status"`
}

type AssignRoleRequest struct {
	RoleIDs []uint64 `json:"roleIds"`
}

type ResetPasswordRequest struct {
	Password string `json:"password"`
}

type Item struct {
	ID        uint64   `json:"id"`
	Username  string   `json:"username"`
	Nickname  string   `json:"nickname"`
	Mobile    string   `json:"mobile"`
	Email     string   `json:"email"`
	DeptID    uint64   `json:"deptId"`
	Status    int8     `json:"status"`
	IsSuper   bool     `json:"isSuper"`
	RoleIDs   []uint64 `json:"roleIds"`
	RoleNames []string `json:"roleNames"`
	CreatedAt string   `json:"createdAt"`
}
