package config

import (
	"fmt"
	"strings"
)

const (
	SystemParamDBType = "dbType"

	DBTypePostgreSQL = "postgresql"
	DBTypeHighGo     = "highgo"
	DBTypeOther      = "other"
)

// NormalizeDBType 全部转化为小写字母，避免ConfigEnv下发的类型和package中使用的字符大小写不一致
func NormalizeDBType(value string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" {
		return DBTypePostgreSQL, nil
	}
	switch normalized {
	case DBTypePostgreSQL, DBTypeHighGo, DBTypeOther:
		return normalized, nil
	default:
		return "", fmt.Errorf("unsupported dbType %q: expected postgresql, highgo, or other", value)
	}
}
