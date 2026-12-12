package storage

import (
	"testing"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
)

func TestExtendMenuPersistenceMatchesJavaTable(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"))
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
	if err := store.GetProductInfo().SaveExtendMenu(&model.ExtendMenu{
		ProductID: "25", AlpStatus: "1", MoStatus: "1",
	}); err != nil {
		t.Fatal(err)
	}
	menus, err := store.GetProductInfo().GetAllExtendMenus()
	if err != nil {
		t.Fatal(err)
	}
	if len(menus) != 1 || menus[0].ProductID != "25" || menus[0].AlpStatus != "1" || menus[0].MoStatus != "1" {
		t.Fatalf("extend menus = %#v", menus)
	}
}
