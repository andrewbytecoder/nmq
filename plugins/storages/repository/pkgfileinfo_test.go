package storage

import (
	"testing"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"github.com/stretchr/testify/require"
)

func TestPkgFileStorageReplacesOneNodeOnly(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"))
	require.NoError(t, err)
	require.NoError(t, AutoMigrate(store))
	require.NoError(t, store.AutoMigrate())
	require.True(t, store.db.Migrator().HasTable("ncp_pkg_file_info"))
	repository := store.GetPkgFileInfo()
	require.NoError(t, repository.ReplacePkgFileInfoByNode("10.0.0.1", "master-1", []model.PkgFileInfo{
		{FileName: "a.zip", FilePath: "/home/ncp/tmp_pkg/a.zip", FileSize: 10},
	}))
	require.NoError(t, repository.ReplacePkgFileInfoByNode("10.0.0.2", "master-2", []model.PkgFileInfo{
		{FileName: "b.zip", FilePath: "/home/ncp/tmp_pkg/b.zip", FileSize: 20},
	}))
	require.NoError(t, repository.ReplacePkgFileInfoByNode("10.0.0.1", "master-1", []model.PkgFileInfo{
		{FileName: "c.zip", FilePath: "/home/ncp/tmp_pkg/c.zip", FileSize: 30},
	}))
	infos, err := repository.GetAllPkgFileInfo()
	require.NoError(t, err)
	require.Len(t, infos, 2)
	require.Equal(t, []string{"c.zip", "b.zip"}, []string{infos[0].FileName, infos[1].FileName})
	byName, err := repository.GetPkgFileInfoByFileName("b.zip")
	require.NoError(t, err)
	require.Len(t, byName, 1)
	require.Equal(t, "10.0.0.2", byName[0].NodeIP)
}
