package config

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	DefaultDatabaseTablePrefix    = "ncp"
	DefaultDatabaseTableSeparator = "_"
	DefaultOperationLogMaxCount   = 10000
)

var databaseTableNamePartPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type DatabaseConfig struct {
	Support              []string `mapstructure:"support" yaml:"support"`
	Type                 string   `mapstructure:"type" yaml:"type"`
	EnableInstall        bool     `mapstructure:"enable_install" yaml:"enable_install"`
	Path                 string   `mapstructure:"path" yaml:"path"`
	Host                 string   `mapstructure:"host" yaml:"host"`
	Port                 int      `mapstructure:"port" yaml:"port"`
	RaftPort             int      `mapstructure:"raft_port" yaml:"raft_port"`
	Addresses            []string `mapstructure:"addresses" yaml:"addresses"`
	DataDir              string   `mapstructure:"data_dir" yaml:"data_dir"`
	Name                 string   `mapstructure:"name" yaml:"name"`
	User                 string   `mapstructure:"user" yaml:"user"`
	Password             string   `mapstructure:"password" yaml:"password"`
	Timeout              string   `mapstructure:"timeout" yaml:"timeout"`
	Consistency          string   `mapstructure:"consistency" yaml:"consistency"`
	TablePrefix          string   `mapstructure:"table_prefix" yaml:"table_prefix"`
	TableSeparator       string   `mapstructure:"table_prefix_separator" yaml:"table_prefix_separator"`
	OperationLogMaxCount int      `mapstructure:"operation_log_max_count" yaml:"operation_log_max_count"`
}

func (c DatabaseConfig) EffectiveOperationLogMaxCount() int {
	if c.OperationLogMaxCount > 0 {
		return c.OperationLogMaxCount
	}
	return DefaultOperationLogMaxCount
}

// EffectiveTablePrefix returns the physical prefix prepended to every NCP table.
func (c DatabaseConfig) EffectiveTablePrefix() (string, error) {
	prefix := strings.TrimSpace(c.TablePrefix)
	if prefix == "" {
		prefix = DefaultDatabaseTablePrefix
	}
	separator := c.TableSeparator
	if separator == "" {
		separator = DefaultDatabaseTableSeparator
	}
	physicalPrefix := prefix + separator
	if !databaseTableNamePartPattern.MatchString(physicalPrefix) {
		return physicalPrefix, fmt.Errorf("database table prefix %q is not a valid SQL identifier prefix", physicalPrefix)
	}
	return physicalPrefix, nil
}

func (c DatabaseConfig) RequestTimeout() time.Duration {
	if value, err := time.ParseDuration(c.Timeout); err == nil && value > 0 {
		return value
	}
	return 10 * time.Second
}

func GetDataBaseSupport() []string {
	return globalConfig.Database.Support
}
