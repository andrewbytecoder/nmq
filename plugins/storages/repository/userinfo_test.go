package storage

import (
	"errors"
	"testing"
	"time"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"gorm.io/gorm"
)

func TestUserStorageJavaCompatibleLifecycle(t *testing.T) {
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

	admin, err := store.GetUserInfo().GetUserByName("admin")
	if err != nil || admin.UserID != 1 || admin.RoleName != "admin" || admin.Password == "" {
		t.Fatalf("admin=%#v err=%v", admin, err)
	}
	if err := store.GetUserInfo().UpdateUserPassword("admin", "changed-hash", time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if err := store.AutoMigrate(); err != nil {
		t.Fatal(err)
	}
	admin, err = store.GetUserInfo().GetUserByName("admin")
	if err != nil || admin.Password != "changed-hash" {
		t.Fatalf("migration overwrote changed admin password: admin=%#v err=%v", admin, err)
	}
	now := time.Now().UnixMilli()
	created := &model.UserInfo{UserName: "operator", Password: "hash", CreateTime: now, UpdateTime: now, Status: "unlocked", RoleName: "operator"}
	if err := store.GetUserInfo().CreateUser(created); err != nil {
		t.Fatal(err)
	}
	if created.UserID != 2 {
		t.Fatalf("created user id=%d", created.UserID)
	}
	created.UserName = "operator2"
	created.Email = stringPointer("operator@example.com")
	if err := store.GetUserInfo().UpdateUser("operator", created); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetUserInfo().GetUserByName("operator"); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("old username error=%v", err)
	}
	renamed, err := store.GetUserInfo().GetUserByName("operator2")
	if err != nil || renamed.Email == nil || *renamed.Email != "operator@example.com" {
		t.Fatalf("renamed=%#v err=%v", renamed, err)
	}
	if err := store.GetUserInfo().UpdateUserPassword("operator2", "new-hash", now+1); err != nil {
		t.Fatal(err)
	}
	renamed, _ = store.GetUserInfo().GetUserByID(2)
	if renamed.Password != "new-hash" || renamed.UpdateTime != now+1 {
		t.Fatalf("password update=%#v", renamed)
	}
	if err := store.GetUserInfo().DeleteUser("operator2"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetUserInfo().GetUserByName("operator2"); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("deleted user error=%v", err)
	}
}

func stringPointer(value string) *string { return &value }
