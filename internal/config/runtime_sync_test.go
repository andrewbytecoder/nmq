package config

import "testing"

func TestRuntimeSyncDefaultsAndDisable(t *testing.T) {
	old := globalConfig.RuntimeSync
	t.Cleanup(func() { globalConfig.RuntimeSync = old })
	globalConfig.RuntimeSync = RuntimeSyncConfig{}
	cfg := GetRuntimeSyncConfig()
	if cfg.KafkaTopic != "p2p.dp_change_notify" || cfg.TimeoutSeconds != 10 || cfg.RetryCount != 2 ||
		cfg.CPSyncPath != "/cps/gui/sig/web/deploy/syncData" || cfg.DeployResultTTL != 10 {
		t.Fatalf("runtime sync defaults = %#v", cfg)
	}
	if !IsRuntimeSyncEnabled() {
		t.Fatal("runtime sync should default to enabled")
	}
	disabled := false
	globalConfig.RuntimeSync.Enable = &disabled
	if IsRuntimeSyncEnabled() {
		t.Fatal("runtime sync disable flag was ignored")
	}
}
