package storage

import (
	"testing"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
)

func TestDeleteProductDataDeletesOnlyRequestedProduct(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.db.AutoMigrate(
		&model.ProductInfo{}, &model.ProductVersionInfo{}, &model.TopoInfo{},
		&model.DeployPort{}, &model.ServiceGroupMng{}, &model.ServiceGroupInfo{},
		&model.CertInfo{}, &model.DeployFileInfo{}, &model.ImagePublishCheckpoint{},
		&model.ExtendMenu{},
	); err != nil {
		t.Fatal(err)
	}
	products := []model.ProductInfo{
		{ProductID: "10", ProductName: "mcs-prod", ProductType: "MCS", ProductVersion: "V1"},
		{ProductID: "11", ProductName: "other-prod", ProductType: "OTHER", ProductVersion: "V1"},
	}
	if err := store.db.Create(&products).Error; err != nil {
		t.Fatal(err)
	}
	if err := store.db.Create(&model.ProductVersionInfo{ProductType: "MCS", ProductVersion: "V1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := store.db.Create(&model.TopoInfo{ID: 101, ProductID: "10", NodeType: model.NodeTypePod}).Error; err != nil {
		t.Fatal(err)
	}
	if err := store.db.Create(&model.DeployPort{PortValue: 8080, UsingServiceID: 101, Namespace: "mcs-prod"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := store.db.Create(&model.ServiceGroupInfo{ProductID: "10", GroupType: "default", GroupName: "mcs", ServiceName: "svc", SystemID: "001"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := store.db.Create(&model.ServiceGroupMng{PodID: 101, SystemID: "001"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := store.db.Create(&model.ImagePublishCheckpoint{ProductID: "10", ArchivePath: "images/a.tar", Digest: "sha256:a", Registry: "harbor"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := store.db.Create(&model.ExtendMenu{ProductID: "10", AlpStatus: "1", MoStatus: "1"}).Error; err != nil {
		t.Fatal(err)
	}

	deleted, err := store.DeleteProductData([]string{"mcs-prod"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(deleted) != 1 || deleted[0].ProductID != "10" {
		t.Fatalf("deleted products = %#v", deleted)
	}
	assertCount(t, store, &model.ProductInfo{}, 1)
	assertCount(t, store, &model.TopoInfo{}, 0)
	assertCount(t, store, &model.DeployPort{}, 0)
	assertCount(t, store, &model.ServiceGroupMng{}, 0)
	assertCount(t, store, &model.ImagePublishCheckpoint{}, 0)
	assertCount(t, store, &model.ExtendMenu{}, 0)
	assertCount(t, store, &model.ProductVersionInfo{}, 0)
}

func TestDeleteProductDataClearsProductsWithClusterState(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.db.AutoMigrate(&model.ProductInfo{}, &model.DeployIpInfo{}); err != nil {
		t.Fatal(err)
	}
	if err := store.db.Create(&model.ProductInfo{ProductID: "10", ProductName: "mcs-prod", ProductType: "MCS", ProductVersion: "V1"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := store.db.Create(&model.DeployIpInfo{ID: 1, InternalIP: "10.0.0.1"}).Error; err != nil {
		t.Fatal(err)
	}

	if _, err := store.DeleteProductData(nil, true); err != nil {
		t.Fatal(err)
	}
	assertCount(t, store, &model.ProductInfo{}, 0)
	assertCount(t, store, &model.DeployIpInfo{}, 0)
}

func TestDeleteProductDataKeepsSharedVersionWhileSameTypeProductRemains(t *testing.T) {
	store, err := NewStorage(SetDbPath(":memory:"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.db.AutoMigrate(&model.ProductInfo{}, &model.ProductVersionInfo{}); err != nil {
		t.Fatal(err)
	}
	products := []model.ProductInfo{
		{ProductID: "43", ProductName: "mcs-one", ProductType: "MCS", ProductVersion: "V1"},
		{ProductID: "44", ProductName: "mcs-two", ProductType: "MCS", ProductVersion: "V1"},
	}
	if err := store.db.Create(&products).Error; err != nil {
		t.Fatal(err)
	}
	if err := store.db.Create(&model.ProductVersionInfo{ProductType: "MCS", ProductVersion: "V1"}).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := store.DeleteProductData([]string{"mcs-one"}, false); err != nil {
		t.Fatal(err)
	}
	assertCount(t, store, &model.ProductInfo{}, 1)
	assertCount(t, store, &model.ProductVersionInfo{}, 1)
	if _, err := store.DeleteProductData([]string{"mcs-two"}, false); err != nil {
		t.Fatal(err)
	}
	assertCount(t, store, &model.ProductVersionInfo{}, 0)
}

func assertCount(t *testing.T, store *Storage, entity any, want int64) {
	t.Helper()
	var got int64
	if err := store.db.Model(entity).Count(&got).Error; err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("%T count = %d, want %d", entity, got, want)
	}
}
