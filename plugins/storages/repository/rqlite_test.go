package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	dpcore "github.com/andrewbytecoder/nmq/interfaces/dpcore"
	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestRQLiteStorageRepositories(t *testing.T) {
	gormDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	backend, err := gormDB.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer backend.Close()
	server := httptest.NewServer(repositoryRQLiteHandler(t, backend))
	defer server.Close()
	store := NewDeferredStorage(nil)
	if err := AutoMigrate(store); err != nil {
		t.Fatal(err)
	}
	if err := store.Initialize(context.Background(), dpcore.StorageOptions{Type: dpcore.StorageRQLite, Addresses: []string{server.URL}}); err != nil {
		t.Fatal(err)
	}
	if err := store.AutoMigrate(); err != nil {
		t.Fatal(err)
	}
	var prefixedTableCount, unprefixedTableCount int
	if err := backend.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'ncp_product_info'`).Scan(&prefixedTableCount); err != nil {
		t.Fatal(err)
	}
	if err := backend.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'product_info'`).Scan(&unprefixedTableCount); err != nil {
		t.Fatal(err)
	}
	if prefixedTableCount != 1 || unprefixedTableCount != 0 {
		t.Fatalf("rqlite table prefix: ncp_product_info=%d product_info=%d", prefixedTableCount, unprefixedTableCount)
	}
	product := &model.ProductInfo{ProductID: "43", ProductName: "mcs", ProductType: "MCS", ProductVersion: "V1"}
	if err := store.GetProductInfo().SaveProductInfo(product); err != nil {
		t.Fatal(err)
	}
	products, err := store.GetProductInfo().GetProductInfoByFilter(model.NewFilterMng().AddFilterByParam("product_id", "43", "="))
	if err != nil || len(products) != 1 || products[0].ProductName != "mcs" {
		t.Fatalf("products = %#v, err=%v", products, err)
	}
	if err := store.GetOperateLogInfo().SetSystemParams([]model.SystemParam{{Code: "dbType", Value: "postgresql"}}); err != nil {
		t.Fatal(err)
	}
	params, err := store.GetOperateLogInfo().GetSystemParamByFilter(model.NewFilterMng().AddFilterByParam("code", "dbType", "="))
	if err != nil || len(params) != 1 {
		t.Fatalf("params = %#v, err=%v", params, err)
	}
	for index := 1; index <= 5; index++ {
		if err := store.GetOperateLogInfo().Create(&model.OperateLog{Opt: "test", ReqTime: int64(index), RespTime: int64(index)}); err != nil {
			t.Fatal(err)
		}
	}
	if deleted, err := store.GetOperateLogInfo().PruneOldest(3); err != nil || deleted != 2 {
		t.Fatalf("rqlite operation log prune deleted=%d err=%v", deleted, err)
	}
	logs, total, err := store.GetOperateLogInfo().FindAll(model.NewPageable().SetPage(0).SetSize(10).SetSortBy("id").SetSortAsc())
	if err != nil || total != 3 || len(logs) != 3 || logs[0].ReqTime != 3 {
		t.Fatalf("rqlite operation logs total=%d logs=%#v err=%v", total, logs, err)
	}
	rows, err := store.GetProductInfo().DeleteProductInfoByFilter(model.NewFilterMng().AddFilterByParam("product_id", "43", "="))
	if err != nil || rows != 1 {
		t.Fatalf("delete rows=%d err=%v", rows, err)
	}
}

// The custom rqlite driver receives one bound value per expanded IN element.
// Guard the full chain (FilterMng -> GORM -> rqlitedriver -> rqlited) against
// regressions such as the "in" operator falling through to "=".
func TestRQLiteFilterMngInOperator(t *testing.T) {
	gormDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	backend, err := gormDB.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer backend.Close()
	server := httptest.NewServer(repositoryRQLiteHandler(t, backend))
	defer server.Close()

	store := NewDeferredStorage(nil)
	if err := AutoMigrate(store); err != nil {
		t.Fatal(err)
	}
	if err := store.Initialize(context.Background(), dpcore.StorageOptions{
		Type: dpcore.StorageRQLite, Addresses: []string{server.URL},
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.AutoMigrate(); err != nil {
		t.Fatal(err)
	}

	topos := []model.TopoInfo{
		{ID: 34, ProductID: "10", NodeType: model.NodeTypeMaster, NodeName: "k8smaster-175",
			NodeIP: "10.161.42.175", Status: model.StatusRunning, CreatedBy: "test"},
		{ID: 45, ProductID: "10", NodeType: model.NodeTypeNode, NodeName: "k8snode-172",
			NodeIP: "10.161.40.172", Status: model.StatusRunning, CreatedBy: "test"},
		{ID: 200, ProductID: "59", ParentID: 34, NodeType: model.NodeTypePod, NodeName: "etcd",
			NodeIP: "10.161.40.172", Status: model.StatusNotDeployed, CreatedBy: "test"},
	}
	if err := store.GetTopoInfo().SaveTopoInfoSlice(topos); err != nil {
		t.Fatal(err)
	}

	for _, op := range []string{"in", "IN"} {
		rows, err := store.GetTopoInfo().GetTopoInfoByFilter(
			model.NewFilterMng().AddFilterByParam(
				"node_type", []string{model.NodeTypeMaster, model.NodeTypeNode}, op,
			),
		)
		if err != nil {
			t.Fatalf("op %q: %v", op, err)
		}
		got := make(map[int]string)
		for _, row := range rows {
			got[row.ID] = row.NodeName
		}
		if len(got) != 2 || got[34] != "k8smaster-175" || got[45] != "k8snode-172" {
			t.Fatalf("op %q: rows = %#v, want MASTER 34 and NODE 45", op, rows)
		}
	}
}

func repositoryRQLiteHandler(t *testing.T, db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/readyz" {
			_, _ = w.Write([]byte(`{"ready":true}`))
			return
		}
		var statements []json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&statements); err != nil {
			t.Errorf("decode: %v", err)
			w.WriteHeader(400)
			return
		}
		results := make([]map[string]any, 0, len(statements))
		for _, raw := range statements {
			query, args := repositoryStatement(t, raw)
			if r.URL.Path == "/db/query" {
				rows, err := db.QueryContext(r.Context(), query, args...)
				if err != nil {
					results = append(results, map[string]any{"error": err.Error()})
					continue
				}
				columns, _ := rows.Columns()
				values := make([][]any, 0)
				for rows.Next() {
					holders := make([]any, len(columns))
					ptrs := make([]any, len(columns))
					for i := range holders {
						ptrs[i] = &holders[i]
					}
					_ = rows.Scan(ptrs...)
					values = append(values, holders)
				}
				_ = rows.Close()
				results = append(results, map[string]any{"columns": columns, "values": values})
			} else {
				result, err := db.ExecContext(r.Context(), query, args...)
				if err != nil {
					results = append(results, map[string]any{"error": err.Error()})
					continue
				}
				last, _ := result.LastInsertId()
				affected, _ := result.RowsAffected()
				results = append(results, map[string]any{"last_insert_id": last, "rows_affected": affected})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": results})
	})
}

func repositoryStatement(t *testing.T, raw json.RawMessage) (string, []any) {
	var query string
	if json.Unmarshal(raw, &query) == nil {
		return query, nil
	}
	var values []any
	if err := json.Unmarshal(raw, &values); err != nil {
		t.Fatal(err)
	}
	return values[0].(string), values[1:]
}
