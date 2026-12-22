package role

type ListQuery struct {
	Page     int
	PageSize int
	Keyword  string
	Status   *int8
}

type SaveRequest struct {
	RoleName    string `json:"roleName"`
	RoleCode    string `json:"roleCode"`
	Description string `json:"description"`
	Status      *int8  `json:"status"`
	Sort        int    `json:"sort"`
}

type AssignRequest struct {
	MenuIDs []uint64 `json:"menuIds"`
}

type Item struct {
	ID          uint64 `json:"id"`
	RoleName    string `json:"roleName"`
	RoleCode    string `json:"roleCode"`
	Description string `json:"description"`
	Status      int8   `json:"status"`
	Sort        int    `json:"sort"`
	CreatedAt   string `json:"createdAt"`
}

type ResourceResult struct {
	MenuIDs []uint64 `json:"menuIds"`
}

type DataScopeRequest struct {
	ScopeType string   `json:"scopeType"`
	DeptIDs   []uint64 `json:"deptIds"`
}

type DataScopeResult struct {
	ScopeType string   `json:"scopeType"`
	DeptIDs   []uint64 `json:"deptIds"`
}

type APIAssignRequest struct {
	APIIDs []uint64 `json:"apiIds"`
}

type APIAssignResult struct {
	APIIDs []uint64 `json:"apiIds"`
}
