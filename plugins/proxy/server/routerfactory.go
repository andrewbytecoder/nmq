package server

import "github.com/andrewbytecoder/nmq/plugins/proxy/server/service"

// RouterFactory 路由工厂
type RouterFactory struct {
	entryPointsTCP []string
	entryPointsUDP []string

	allowACMEByPass map[string]bool

	managerFactory *service.ManagerFactory
}
