package server

// RouterFactory 路由工厂
type RouterFactory struct {
	entryPointsTCP []string
	entryPointsUDP []string

	allowACMEByPass map[string]bool
}
