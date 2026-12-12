package storage

import (
	"testing"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"go.uber.org/zap"
)

func TestPruneOldestOperationLogsKeepsNewestRows(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"), SetLogger(zap.NewNop()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := AutoMigrate(store); err != nil {
		t.Fatal(err)
	}
	if err := store.AutoMigrate(); err != nil {
		t.Fatal(err)
	}
	repository := store.GetOperateLogInfo()
	for index := 1; index <= 5; index++ {
		if err := repository.Create(&model.OperateLog{Opt: "operation", ReqTime: int64(index), RespTime: int64(index)}); err != nil {
			t.Fatal(err)
		}
	}
	deleted, err := repository.PruneOldest(3)
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 2 {
		t.Fatalf("deleted=%d, want 2", deleted)
	}
	logs, total, err := repository.FindAll(model.NewPageable().SetPage(0).SetSize(10).SetSortBy("id").SetSortAsc())
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(logs) != 3 || logs[0].ReqTime != 3 || logs[2].ReqTime != 5 {
		t.Fatalf("total=%d logs=%#v", total, logs)
	}
}
