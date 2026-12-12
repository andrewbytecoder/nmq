package config

import "strings"

// IsYspSystemUpgradeService identifies components owned by the separate YSP upgrade workflow.
// They must not be offered to or executed by /dp/upgrade/upgradeService.
func IsYspSystemUpgradeService(serviceName string) bool {
	switch strings.ToLower(strings.TrimSpace(serviceName)) {
	case "ui", "dp", "harbor", "k8s":
		return true
	default:
		return false
	}
}
