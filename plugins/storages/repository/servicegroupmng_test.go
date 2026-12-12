package storage

import (
	"testing"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"github.com/stretchr/testify/require"
)

func TestReplaceServiceGroupInfoPersistsAllServicesAndMigratesMembership(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"))
	require.NoError(t, err)
	require.NoError(t, AutoMigrate(store))
	require.NoError(t, store.AutoMigrate())
	repository := store.GetServiceGroupMng()

	require.NoError(t, repository.ReplaceServiceGroupInfo("200", []model.ServiceGroupInfo{
		{ProductID: "200", GroupType: "puc", GroupName: "one", ServiceName: "svc-a", SystemID: "001"},
		{ProductID: "200", GroupType: "puc", GroupName: "one", ServiceName: "svc-b", SystemID: "001"},
	}))
	require.NoError(t, store.db.Create(&model.ServiceGroupMng{PodID: 31, SystemID: "001"}).Error)

	require.NoError(t, repository.ReplaceServiceGroupInfo("200", []model.ServiceGroupInfo{
		{ProductID: "200", GroupType: "puc", GroupName: "one", ServiceName: "svc-a", SystemID: "009"},
		{ProductID: "200", GroupType: "puc", GroupName: "one", ServiceName: "svc-c", SystemID: "009"},
	}))
	infos, err := repository.GetServiceGroupInfoByProductID("200")
	require.NoError(t, err)
	require.Len(t, infos, 2)
	require.Equal(t, []string{"svc-a", "svc-c"}, []string{infos[0].ServiceName, infos[1].ServiceName})
	members, err := repository.GetServiceGroupMngBySystemID("009")
	require.NoError(t, err)
	require.Len(t, members, 1)
	require.Equal(t, 31, members[0].PodID)
}

func TestReplaceServiceGroupInfoDeletesMembershipForRemovedGroup(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"))
	require.NoError(t, err)
	require.NoError(t, AutoMigrate(store))
	require.NoError(t, store.AutoMigrate())
	repository := store.GetServiceGroupMng()
	require.NoError(t, repository.ReplaceServiceGroupInfo("200", []model.ServiceGroupInfo{
		{ProductID: "200", GroupType: "puc", GroupName: "one", ServiceName: "svc-a", SystemID: "001"},
	}))
	require.NoError(t, store.db.Create(&model.ServiceGroupMng{PodID: 31, SystemID: "001"}).Error)

	require.NoError(t, repository.ReplaceServiceGroupInfo("200", nil))
	members, err := repository.GetServiceGroupMngBySystemID("001")
	require.NoError(t, err)
	require.Empty(t, members)
}

func TestReplaceServiceGroupInfoSupportsSystemIDSwap(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"))
	require.NoError(t, err)
	require.NoError(t, AutoMigrate(store))
	require.NoError(t, store.AutoMigrate())
	repository := store.GetServiceGroupMng()
	require.NoError(t, repository.ReplaceServiceGroupInfo("200", []model.ServiceGroupInfo{
		{ProductID: "200", GroupType: "puc", GroupName: "one", ServiceName: "svc-a", SystemID: "001"},
		{ProductID: "200", GroupType: "puc", GroupName: "two", ServiceName: "svc-b", SystemID: "002"},
	}))
	require.NoError(t, store.db.Create(&[]model.ServiceGroupMng{{PodID: 31, SystemID: "001"}, {PodID: 32, SystemID: "002"}}).Error)

	require.NoError(t, repository.ReplaceServiceGroupInfo("200", []model.ServiceGroupInfo{
		{ProductID: "200", GroupType: "puc", GroupName: "one", ServiceName: "svc-a", SystemID: "002"},
		{ProductID: "200", GroupType: "puc", GroupName: "two", ServiceName: "svc-b", SystemID: "001"},
	}))
	one, err := repository.GetServiceGroupMngBySystemID("001")
	require.NoError(t, err)
	two, err := repository.GetServiceGroupMngBySystemID("002")
	require.NoError(t, err)
	require.Len(t, one, 1)
	require.Len(t, two, 1)
	require.Equal(t, 32, one[0].PodID)
	require.Equal(t, 31, two[0].PodID)
}
