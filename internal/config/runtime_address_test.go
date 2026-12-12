package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateRuntimeAddressPersistsTopLevelAndDPAddress(t *testing.T) {
	old := globalConfig
	t.Cleanup(func() { globalConfig = old })
	workDir := t.TempDir()
	configDir := filepath.Join(workDir, "config")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(configDir, "ncp.yaml")
	original := "address: 127.0.0.1\ndp:\n  address: 127.0.0.1\n  port: 12175\ndatabase:\n  type: rqlite\n"
	if err := os.WriteFile(path, []byte(original), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := UpdateRuntimeAddress(path, workDir, "10.168.8.189"); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	if !strings.Contains(text, "address: 10.168.8.189") || GetAddress() != "10.168.8.189" || GetDpAddress() != "10.168.8.189" {
		t.Fatalf("updated config=%s memory=%s/%s", text, GetAddress(), GetDpAddress())
	}
	if !strings.Contains(text, "dp:\n  address: 10.168.8.189\n  port: 12175") || strings.Contains(text, "dp:\n    address:") {
		t.Fatalf("updated config does not use two-space YAML indentation:\n%s", text)
	}
	backup, err := os.ReadFile(path + ".address.bak")
	if err != nil || string(backup) != original {
		t.Fatalf("backup=%q err=%v", backup, err)
	}
}

func TestWriteRuntimeAddressConfigCreatesPeerSpecificCopy(t *testing.T) {
	directory := t.TempDir()
	source := filepath.Join(directory, "ncp.yaml")
	target := filepath.Join(directory, "peer.yaml")
	original := "address: 10.0.0.1\ndp:\n  address: 10.0.0.1\n"
	if err := os.WriteFile(source, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteRuntimeAddressConfig(source, target, "10.0.0.2"); err != nil {
		t.Fatal(err)
	}
	sourceContent, _ := os.ReadFile(source)
	peerContent, _ := os.ReadFile(target)
	if string(sourceContent) != original || !strings.Contains(string(peerContent), "address: 10.0.0.2") {
		t.Fatalf("source=%q peer=%q", sourceContent, peerContent)
	}
}
