package config

import "testing"

func TestNormalizeConfigIdSettingsAppliesDefaults(t *testing.T) {
	config := Config{}
	if err := normalizeConfigIdSettings(&config); err != nil {
		t.Fatalf("normalizeConfigIdSettings() error = %v", err)
	}
	if config.ConfigIdGenStrategy != ConfigIdAutoIncrement.String() {
		t.Fatalf("strategy = %q", config.ConfigIdGenStrategy)
	}
	if config.ConfigIdLayout != DefaultConfigIdLayout() {
		t.Fatalf("layout = %#v", config.ConfigIdLayout)
	}
}

func TestNormalizeConfigIdSettingsRejectsIncompleteHashLayout(t *testing.T) {
	config := Config{
		ConfigIdGenStrategy: ConfigIdHash.String(),
		ConfigIdLayout:      ConfigIdLayout{MaxIDCs: 8},
	}
	if err := normalizeConfigIdSettings(&config); err == nil {
		t.Fatal("normalizeConfigIdSettings() error = nil, want invalid layout error")
	}
}

func TestNormalizeConfigIdSettingsForcesAutoIncrementWithoutPlatformConfig(t *testing.T) {
	enabled := false
	config := Config{
		PlatConfig:          PlatConfigSettings{EnablePlatConfig: &enabled},
		ConfigIdGenStrategy: ConfigIdHash.String(),
	}
	if err := normalizeConfigIdSettings(&config); err != nil {
		t.Fatalf("normalizeConfigIdSettings() error = %v", err)
	}
	if config.ConfigIdGenStrategy != ConfigIdAutoIncrement.String() {
		t.Fatalf("strategy = %q, want %q", config.ConfigIdGenStrategy, ConfigIdAutoIncrement.String())
	}
}

func TestDisabledPlatformConfigIgnoresPlatformIDCAndHashStrategy(t *testing.T) {
	oldConfig := *GetConfig()
	oldPlatConfig := *GetPlatConfig()
	t.Cleanup(func() {
		*GetConfig() = oldConfig
		*GetPlatConfig() = oldPlatConfig
		SetOwnerIdcName("dc1")
	})
	enabled := false
	GetConfig().PlatConfig.EnablePlatConfig = &enabled
	GetConfig().ConfigIdGenStrategy = ConfigIdHash.String()
	*GetPlatConfig() = PlatConfig{Global: GlobalConfig{LocalDCName: "platform-dc"}}
	SetOwnerIdcName("frontend-dc")
	if got := GetConfigIdGenStrategy(); got != ConfigIdAutoIncrement.String() {
		t.Fatalf("strategy = %q", got)
	}
	if got := GetOwnerIdcName(); got != "frontend-dc" {
		t.Fatalf("owner IDC = %q", got)
	}
}
