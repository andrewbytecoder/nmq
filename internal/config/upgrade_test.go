package config

import "testing"

func TestIsYspSystemUpgradeService(t *testing.T) {
	for _, serviceName := range []string{"UI", "dp", "Harbor", " K8S "} {
		if !IsYspSystemUpgradeService(serviceName) {
			t.Fatalf("IsYspSystemUpgradeService(%q) = false", serviceName)
		}
	}
	for _, serviceName := range []string{"wp", "prometheus", "grafana", "cdwdb"} {
		if IsYspSystemUpgradeService(serviceName) {
			t.Fatalf("IsYspSystemUpgradeService(%q) = true", serviceName)
		}
	}
}
