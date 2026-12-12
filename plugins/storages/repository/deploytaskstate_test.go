package storage

import (
	"testing"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"github.com/stretchr/testify/require"
)

func TestDeployTaskStateStorageKeepsLatestState(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"))
	require.NoError(t, err)
	require.NoError(t, AutoMigrate(store))
	require.NoError(t, store.AutoMigrate())

	history := store.GetDeployTaskStateHistory()
	require.NoError(t, history.SaveTaskState(&model.DeployTaskState{TaskID: "old", ProgressJsonStr: `{"taskId":"old"}`}))
	require.NoError(t, history.SaveTaskState(&model.DeployTaskState{TaskID: "new", ProgressJsonStr: `{"taskId":"new"}`}))

	states, err := history.GetTaskStates()
	require.NoError(t, err)
	require.Equal(t, []model.DeployTaskState{{TaskID: "new", ProgressJsonStr: `{"taskId":"new"}`}}, states)
}
