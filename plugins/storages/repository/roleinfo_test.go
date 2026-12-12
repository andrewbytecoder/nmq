package storage

import (
	"testing"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
)

func TestRoleStorageSeedsAdminAndCreatesRoleTransactionally(t *testing.T) {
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
	roles, err := store.GetRoleInfo().GetAllRoles()
	if err != nil || len(roles) != 1 || roles[0].RoleName != "admin" || roles[0].RoleID != 1 {
		t.Fatalf("seeded roles=%#v err=%v", roles, err)
	}
	role := &model.RoleInfo{RoleName: "operator", Description: "operator role", Type: "enable", ProductIDs: "25"}
	if err := store.GetRoleInfo().CreateRole(role, []int64{10002, 10007, 10002}); err != nil {
		t.Fatal(err)
	}
	if role.RoleID != 2 {
		t.Fatalf("allocated role id=%d", role.RoleID)
	}
	resourceIDs, err := store.GetRoleInfo().GetRoleResourceIDs("operator")
	if err != nil || len(resourceIDs) != 2 || resourceIDs[0] != 10002 || resourceIDs[1] != 10007 {
		t.Fatalf("role resources=%#v err=%v", resourceIDs, err)
	}
	duplicate := &model.RoleInfo{RoleName: "operator", Type: "enable"}
	if err := store.GetRoleInfo().CreateRole(duplicate, []int64{10008}); err == nil {
		t.Fatal("duplicate role name was accepted")
	}
	resourceIDs, err = store.GetRoleInfo().GetRoleResourceIDs("operator")
	if err != nil || len(resourceIDs) != 2 {
		t.Fatalf("duplicate transaction changed resources=%#v err=%v", resourceIDs, err)
	}
}
