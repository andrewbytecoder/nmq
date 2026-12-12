package storage

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPersistRQLiteMetadataReplacesClusterInventory(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"), SetTablePrefix("shared__"))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })

	require.NoError(t, store.PersistRQLiteMetadata([]string{"http://node-1:4001", "http://node-2:4001"}))
	require.NoError(t, store.PersistRQLiteMetadata([]string{"http://node-3:4001"}))

	var rows []struct {
		Address   string
		IsPrimary bool
	}
	require.NoError(t, store.db.Table("shared__rqlite_nodes").Find(&rows).Error)
	require.False(t, store.db.Migrator().HasTable("ncp_rqlite_nodes"))
	require.Equal(t, []struct {
		Address   string
		IsPrimary bool
	}{{Address: "http://node-3:4001", IsPrimary: true}}, rows)
}
