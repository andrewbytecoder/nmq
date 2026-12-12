package storage

import (
	"strings"
	"testing"
	"time"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"github.com/stretchr/testify/require"
)

func TestAutoMigrateCreatesCertInfoTable(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"))
	require.NoError(t, err)

	err = AutoMigrate(store)
	require.NoError(t, err)

	err = store.AutoMigrate()
	require.NoError(t, err)

	require.True(t, store.db.Migrator().HasTable(&model.CertInfo{}))
	require.True(t, store.db.Migrator().HasTable(&model.ImagePublishCheckpoint{}))
	require.True(t, store.db.Migrator().HasTable("ncp_cert_info"))
	require.False(t, store.db.Migrator().HasTable("cert_info"))
	var tableNames []string
	require.NoError(t, store.db.Raw(
		`SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name`,
	).Scan(&tableNames).Error)
	require.NotEmpty(t, tableNames)
	for _, tableName := range tableNames {
		require.Truef(t, strings.HasPrefix(tableName, "ncp_"), "table %q has no NCP prefix", tableName)
	}
}

func TestAutoMigrateUsesConfiguredTablePrefix(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"), SetTablePrefix("shared__"))
	require.NoError(t, err)
	require.NoError(t, AutoMigrate(store))
	require.NoError(t, store.AutoMigrate())
	require.True(t, store.db.Migrator().HasTable("shared__product_info"))
	require.False(t, store.db.Migrator().HasTable("ncp_product_info"))
	require.False(t, store.db.Migrator().HasTable("product_info"))
}

func TestStorageRejectsUnsafeTablePrefix(t *testing.T) {
	_, err := NewStorage(SetDbPath(":memory:"), SetTablePrefix("ncp-;"))
	require.Error(t, err)
}

func TestImagePublishCheckpointStorage(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"))
	require.NoError(t, err)
	require.NoError(t, AutoMigrate(store))
	require.NoError(t, store.AutoMigrate())

	repository := store.GetDeployInfo()
	checkpoint := &model.ImagePublishCheckpoint{
		ProductID: "10", ProductName: "base-services", ProductType: "YsP",
		ArchivePath: "platform/cdwdb.tar", RemotePath: "/home/ncp/packages/YsP-10/image/platform/cdwdb.tar",
		Digest: "abc123", Registry: "10.161.42.72:30003", PublishedAt: 1794556800,
	}
	require.NoError(t, repository.SaveImagePublishCheckpoint(checkpoint))

	filter := model.NewFilterMng().
		AddFilterByParam("product_id", "10", "=").
		AddFilterByParam("archive_path", "platform/cdwdb.tar", "=").
		AddFilterByParam("digest", "abc123", "=").
		AddFilterByParam("registry", "10.161.42.72:30003", "=")
	items, err := repository.GetImagePublishCheckpointByFilter(filter)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "base-services", items[0].ProductName)
	differentDigest, err := repository.GetImagePublishCheckpointByFilter(
		model.NewFilterMng().
			AddFilterByParam("product_id", "10", "=").
			AddFilterByParam("archive_path", "platform/cdwdb.tar", "=").
			AddFilterByParam("digest", "different", "=").
			AddFilterByParam("registry", "10.161.42.72:30003", "="))
	require.NoError(t, err)
	require.Empty(t, differentDigest)

	rows, err := repository.DeleteImagePublishCheckpointByFilter(
		model.NewFilterMng().AddFilterByParam("product_id", "10", "="))
	require.NoError(t, err)
	require.Equal(t, int64(1), rows)
}

func TestAutoMigrateAddsTopologyRuntimeColumns(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"))
	require.NoError(t, err)
	require.NoError(t, AutoMigrate(store))
	require.NoError(t, store.AutoMigrate())

	for _, column := range []string{"replicas", "role", "kind"} {
		require.True(t, store.db.Migrator().HasColumn(&model.TopoInfo{}, column), column)
	}
}

func TestReadSQLiteTableReturnsColumnsAndRows(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"))
	require.NoError(t, err)

	err = store.db.Exec(`CREATE TABLE ncp_cert_info (product_id TEXT, file_name TEXT, md5 TEXT, expire_timestamp INTEGER)`).Error
	require.NoError(t, err)
	err = store.db.Exec(`INSERT INTO ncp_cert_info (product_id, file_name, md5, expire_timestamp) VALUES (?, ?, ?, ?)`,
		"prod-a", "tls.crt", "abc123", 1780000000).Error
	require.NoError(t, err)

	columns, rows, total, err := store.ReadSQLiteTable("ncp_cert_info", 1, 20)
	require.NoError(t, err)
	require.Equal(t, []string{"product_id", "file_name", "md5", "expire_timestamp"}, columns)
	require.Equal(t, int64(1), total)
	require.Len(t, rows, 1)
	require.Equal(t, "prod-a", rows[0]["product_id"])
	require.Equal(t, "tls.crt", rows[0]["file_name"])
}

func TestSaveTopoInfoSliceUpsertsByID(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"))
	require.NoError(t, err)

	err = AutoMigrate(store)
	require.NoError(t, err)

	err = store.AutoMigrate()
	require.NoError(t, err)

	topoStore := store.GetTopoInfo()
	createdAt := time.Date(2026, time.July, 29, 15, 13, 1, 0, time.UTC)
	port := 8080
	items := []model.TopoInfo{
		{
			ID:          1,
			ProductID:   "prod-1",
			ParentID:    0,
			NodeType:    model.NodeTypeMaster,
			NodeName:    "master-1",
			NodeIP:      "127.0.0.1",
			Port:        &port,
			Status:      model.StatusNotDeployed,
			CreatedDate: createdAt,
			CreatedBy:   "test",
			Replicas:    3,
			Role:        "none",
			Kind:        "sts",
		},
	}

	err = topoStore.SaveTopoInfoSlice(items)
	require.NoError(t, err)

	items[0].NodeName = "master-1-updated"
	err = topoStore.SaveTopoInfoSlice(items)
	require.NoError(t, err)

	saved, err := topoStore.GetTopoById(1)
	require.NoError(t, err)
	require.Equal(t, "prod-1", saved.ProductID)
	require.Equal(t, "master-1-updated", saved.NodeName)
	require.Equal(t, 3, saved.Replicas)
	require.Equal(t, "none", saved.Role)
	require.Equal(t, "sts", saved.Kind)
}
