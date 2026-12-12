package version

import "testing"

func TestGetManifest(t *testing.T) {
	manifest, err := GetManifest()
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Name != "nmq" {
		t.Fatalf("manifest name = %q, want nmq", manifest.Name)
	}
	if len(manifest.Components) == 0 {
		t.Fatal("component manifest is empty")
	}
}

func TestGetComponentVersion(t *testing.T) {
	info, err := GetComponentVersion("mq")
	if err != nil {
		t.Fatal(err)
	}
	if info.Version == "" {
		t.Fatal("mq version is empty")
	}
}

func TestGetComponentVersionNotFound(t *testing.T) {
	if _, err := GetComponentVersion("not-exist"); err == nil {
		t.Fatal("expected an error for an unknown component")
	}
}
