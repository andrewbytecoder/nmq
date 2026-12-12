package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadPlatConfigFromWorkDir(t *testing.T) {
	oldConfig := platConfig
	oldPath := platConfigPath
	oldOwner := ownerIdcName
	t.Cleanup(func() {
		platConfig = oldConfig
		platConfigPath = oldPath
		ownerIdcName = oldOwner
	})

	workDir := t.TempDir()
	content := []byte(`
global:
  localDCName: dc-primary
  dcList:
    - name: dc-primary
      local: true
    - name: dc-backup
      local: false
  workerNodes:
    - worker-1
    - worker-2
  storage:
    fileFs:
      storageClass: shared-files
      accessMode: ReadWriteMany
products:
  MCS:
    namespace: mcs-prod
    nodeSelector:
      appnoderole: mcs
network:
  externalNetwork:
    gateway:
      enabled: true
      vipAddressPool: external-pool
`)
	if err := os.WriteFile(filepath.Join(workDir, PlatConfigFileName), content, 0o600); err != nil {
		t.Fatalf("write platform config: %v", err)
	}

	if err := LoadPlatConfig(workDir); err != nil {
		t.Fatalf("LoadPlatConfig() error = %v", err)
	}

	if got := GetOwnerIdcName(); got != "dc-primary" {
		t.Fatalf("GetOwnerIdcName() = %q, want dc-primary", got)
	}
	if got, want := GetPlatConfig().GetIdcList(), []string{"dc-primary", "dc-backup"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("GetIdcList() = %v, want %v", got, want)
	}
	if got, want := GetPlatConfig().GetWorkerNodes(), []string{"worker-1", "worker-2"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("GetWorkerNodes() = %v, want %v", got, want)
	}
	if got := GetPlatConfig().GetProductDetailByType("MCS"); got.Namespace != "mcs-prod" || got.NodeSelector["appnoderole"] != "mcs" {
		t.Fatalf("GetProductDetailByType(MCS) = %#v", got)
	}
	if !GetPlatConfig().UsesPVCStorage() {
		t.Fatal("UsesPVCStorage() = false, want true")
	}
	if got := GetPlatConfig().Network.ExternalNetwork.Gateway.VIPAddressPool; got != "external-pool" {
		t.Fatalf("external gateway VIP address pool = %q, want external-pool", got)
	}

	updated := []byte("global:\n  localDCName: dc-reloaded\n")
	if err := os.WriteFile(filepath.Join(workDir, PlatConfigFileName), updated, 0o600); err != nil {
		t.Fatalf("rewrite platform config: %v", err)
	}
	if err := ReloadPlatConfig(); err != nil {
		t.Fatalf("ReloadPlatConfig() error = %v", err)
	}
	if got := GetPlatConfig().GetLocalIdcName(); got != "dc-reloaded" {
		t.Fatalf("reloaded local IDC = %q, want dc-reloaded", got)
	}
}

func TestParsePlatConfigDoesNotReplaceConfigOnError(t *testing.T) {
	oldConfig := platConfig
	oldPath := platConfigPath
	t.Cleanup(func() {
		platConfig = oldConfig
		platConfigPath = oldPath
	})

	platConfig = PlatConfig{Global: GlobalConfig{LocalDCName: "existing"}}
	invalidPath := filepath.Join(t.TempDir(), PlatConfigFileName)
	if err := os.WriteFile(invalidPath, []byte("global: ["), 0o600); err != nil {
		t.Fatalf("write invalid platform config: %v", err)
	}

	if err := ParsePlatConfig(invalidPath); err == nil {
		t.Fatal("ParsePlatConfig() error = nil, want YAML parse error")
	}
	if got := GetPlatConfig().GetLocalIdcName(); got != "existing" {
		t.Fatalf("platform config changed after parse error: %q", got)
	}
}
