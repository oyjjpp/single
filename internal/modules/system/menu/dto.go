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
