package storage

import (
	"context"
	"errors"
	"testing"

	dpcore "github.com/andrewbytecoder/nmq/interfaces/dpcore"
)

func TestDeferredStorageKeepsRepositoryStable(t *testing.T) {
	store := NewDeferredStorage(nil)
	products := store.GetProductInfo()
	if _, err := products.GetAllProductInfo(); !errors.Is(err, dpcore.ErrStorageNotReady) {
		t.Fatalf("uninitialized query error = %v", err)
	}
	if err := store.Initialize(context.Background(), dpcore.StorageOptions{Type: dpcore.StorageSqlite, Path: ":memory:"}); err != nil {
		t.Fatal(err)
	}
	if err := AutoMigrate(store); err != nil {
		t.Fatal(err)
	}
	if err := store.AutoMigrate(); err != nil {
		t.Fatal(err)
	}
	if products != store.GetProductInfo() {
		t.Fatal("repository pointer changed after initialization")
	}
	if _, err := products.GetAllProductInfo(); err != nil {
		t.Fatal(err)
	}
}
