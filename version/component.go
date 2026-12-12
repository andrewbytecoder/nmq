package version

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed assets
var assetsFS embed.FS

const ComponentVersionFile = "assets/component-version.json"

type ComponentInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type ComponentVersionManifest struct {
	Name       string          `json:"name"`
	Version    string          `json:"version"`
	Components []ComponentInfo `json:"components"`
}

func AssetFS() embed.FS { return assetsFS }

func ReadComponentVersion() ([]byte, error) {
	return assetsFS.ReadFile(ComponentVersionFile)
}

func GetManifest() (*ComponentVersionManifest, error) {
	data, err := ReadComponentVersion()
	if err != nil {
		return nil, fmt.Errorf("read embedded %s: %w", ComponentVersionFile, err)
	}
	var manifest ComponentVersionManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("parse %s: %w", ComponentVersionFile, err)
	}
	return &manifest, nil
}

func GetComponentVersion(name string) (*ComponentInfo, error) {
	manifest, err := GetManifest()
	if err != nil {
		return nil, err
	}
	for _, component := range manifest.Components {
		if component.Name == name {
			info := component
			return &info, nil
		}
	}
	return nil, fmt.Errorf("component %q not found in %s", name, ComponentVersionFile)
}
