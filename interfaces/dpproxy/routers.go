package dpproxy

// RouteInfo represents a request route's specification which contains method and path and its handler.
type RouteInfo struct {
	Method  string `json:"method"`
	Path    string `json:"path"`
	Handler string `json:"handler"`
}

type IRouter interface {
	GetRoutes() []RouteInfo
}
