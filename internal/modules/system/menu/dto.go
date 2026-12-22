package menu

type Item struct {
	ID         uint64 `json:"id"`
	Name       string `json:"name"`
	Type       int8   `json:"type"`
	Path       string `json:"path"`
	RouteName  string `json:"routeName,omitempty"`
	Component  string `json:"component,omitempty"`
	Permission string `json:"permission,omitempty"`
	Icon       string `json:"icon,omitempty"`
	Visible    bool   `json:"visible"`
	KeepAlive  bool   `json:"keepAlive"`
	External   bool   `json:"external"`
	Children   []Item `json:"children,omitempty"`
}

type AdminItem struct {
	ID         uint64      `json:"id"`
	ParentID   uint64      `json:"parentId"`
	Name       string      `json:"name"`
	Type       int8        `json:"type"`
	Path       string      `json:"path"`
	RouteName  string      `json:"routeName"`
	Component  string      `json:"component"`
	Permission string      `json:"permission"`
	Icon       string      `json:"icon"`
	Sort       int         `json:"sort"`
	Visible    bool        `json:"visible"`
	Status     int8        `json:"status"`
	KeepAlive  bool        `json:"keepAlive"`
	External   bool        `json:"external"`
	Children   []AdminItem `json:"children,omitempty"`
}

type SaveRequest struct {
	ParentID   uint64 `json:"parentId"`
	MenuName   string `json:"menuName"`
	MenuType   int8   `json:"menuType"`
	RouteName  string `json:"routeName"`
	RoutePath  string `json:"routePath"`
	Component  string `json:"component"`
	Permission string `json:"permission"`
	Icon       string `json:"icon"`
	Sort       int    `json:"sort"`
	Visible    *bool  `json:"visible"`
	Status     *int8  `json:"status"`
	KeepAlive  *bool  `json:"keepAlive"`
	External   *bool  `json:"external"`
}

type SortItem struct {
	ID   uint64 `json:"id"`
	Sort int    `json:"sort"`
}

type SortRequest struct {
	Items []SortItem `json:"items"`
}
