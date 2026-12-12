package config

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestDatabaseEffectiveTablePrefix(t *testing.T) {
	for name, database := range map[string]struct {
		config DatabaseConfig
		want   string
	}{
		"default": {want: "ncp_"},
		"custom":  {config: DatabaseConfig{TablePrefix: "tenant", TableSeparator: "__"}, want: "tenant__"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := database.config.EffectiveTablePrefix()
			if err != nil {
				t.Fatal(err)
			}
			if got != database.want {
				t.Fatalf("EffectiveTablePrefix()=%q want=%q", got, database.want)
			}
		})
	}
}

func TestDatabaseEffectiveTablePrefixRejectsUnsafeValue(t *testing.T) {
	if _, err := (DatabaseConfig{TablePrefix: "ncp;drop", TableSeparator: "_"}).EffectiveTablePrefix(); err == nil {
		t.Fatal("unsafe table prefix was accepted")
	}
}

func TestViperParsesDatabaseTablePrefix(t *testing.T) {
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(strings.NewReader("database:\n  table_prefix: tenant\n  table_prefix_separator: '__'\n")); err != nil {
		t.Fatal(err)
	}
	var parsed Config
	if err := v.Unmarshal(&parsed); err != nil {
		t.Fatal(err)
	}
	physicalPrefix, err := parsed.Database.EffectiveTablePrefix()
	if err != nil {
		t.Fatal(err)
	}
	if physicalPrefix != "tenant__" {
		t.Fatalf("physical prefix=%q", physicalPrefix)
	}
}

func TestOperationLogMaxCountDefaultsToJavaLimit(t *testing.T) {
	if got := (DatabaseConfig{}).EffectiveOperationLogMaxCount(); got != 10000 {
		t.Fatalf("default operation log max count = %d", got)
	}
	if got := (DatabaseConfig{OperationLogMaxCount: 2500}).EffectiveOperationLogMaxCount(); got != 2500 {
		t.Fatalf("configured operation log max count = %d", got)
	}
}
