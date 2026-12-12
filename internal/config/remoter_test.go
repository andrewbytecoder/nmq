package config

import (
	"testing"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

func TestRemoterConfigSSHEnabledDefaultsToTrue(t *testing.T) {
	if !(RemoterConfig{}).SSHEnabled() {
		t.Fatal("SSHEnabled() = false for an omitted setting")
	}
}

func TestRemoterConfigSSHEnabledHonorsExplicitFalse(t *testing.T) {
	enabled := false
	if (RemoterConfig{EnableSSH: &enabled}).SSHEnabled() {
		t.Fatal("SSHEnabled() = true, want false")
	}
}

func TestRemoterConfigParsesExplicitFalse(t *testing.T) {
	var config struct {
		Remoter RemoterConfig `yaml:"remoter"`
	}
	if err := yaml.Unmarshal([]byte("remoter:\n  enable_ssh: false\n"), &config); err != nil {
		t.Fatalf("yaml.Unmarshal() error = %v", err)
	}
	if config.Remoter.SSHEnabled() {
		t.Fatal("parsed SSHEnabled() = true, want false")
	}
}

func TestViperParsesExplicitFalseIntoConfig(t *testing.T) {
	v := viper.New()
	v.Set("remoter.enable_ssh", false)
	var config Config
	if err := v.Unmarshal(&config); err != nil {
		t.Fatalf("viper.Unmarshal() error = %v", err)
	}
	if config.Remoter.EnableSSH == nil || *config.Remoter.EnableSSH {
		t.Fatalf("EnableSSH = %v, want explicit false", config.Remoter.EnableSSH)
	}
}
