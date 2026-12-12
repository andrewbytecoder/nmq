package model

import "gorm.io/gorm/schema"

// Namer is GORM's connection-scoped naming strategy. Models use it so the
// configured NCP table prefix applies even when the legacy base name is fixed.
type Namer = schema.Namer

func tableName(namer Namer, baseName string) string {
	return namer.TableName(baseName)
}
