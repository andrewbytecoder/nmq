package storages

import (
	"testing"

	"github.com/andrewbytecoder/nmq/internal/config"
)

func TestStorageOptionsUsesConfiguredTablePrefix(t *testing.T) {
	options := storageOptions("", config.DatabaseConfig{TablePrefix: "tenant", TableSeparator: "__"})
	if options.TablePrefix != "tenant__" {
		t.Fatalf("TablePrefix=%q", options.TablePrefix)
	}
}
