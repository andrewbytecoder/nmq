package files

import (
	"strings"
	"testing"
)

func TestMarshalYAMLUsesTwoSpaceIndentation(t *testing.T) {
	content, err := MarshalYAML(map[string]any{
		"server": map[string]any{
			"http": map[string]any{"port": 12175},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	if !strings.Contains(text, "server:\n  http:\n    port: 12175\n") {
		t.Fatalf("YAML does not use two spaces per level:\n%s", text)
	}
	if strings.Contains(text, "server:\n    http:") {
		t.Fatalf("YAML still uses four spaces per level:\n%s", text)
	}
}
