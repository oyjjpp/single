package constants

const (
	HeaderRequestID = "X-Request-ID"
	ContextRequestID = "request_id"
	ContextPrincipal = "principal"

	StatusDisabled int8 = 0
	StatusEnabled  int8 = 1

	MenuTypeDirectory int8 = 1
	MenuTypeMenu      int8 = 2
	MenuTypeButton    int8 = 3

	DataScopeAll       = "ALL"
	DataScopeDept      = "DEPT"
	DataScopeDeptChild = "DEPT_CHILD"
	DataScopeSelf      = "SELF"
	DataScopeCustom    = "CUSTOM"

	DefaultTenantCode = "default"
)
