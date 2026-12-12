package rqlitedriver

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestDriverExecQueryAndTransaction(t *testing.T) {
	gormDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	backend, err := gormDB.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer backend.Close()
	server := httptest.NewServer(fakeRQLiteHandler(t, backend))
	defer server.Close()
	db, err := Open([]string{server.URL}, 0, "", "", "strong")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO items(id,name) VALUES(?,?)`, 1, "one"); err != nil {
		t.Fatal(err)
	}
	var name string
	if err := db.QueryRowContext(ctx, `SELECT name FROM items WHERE id=?`, 1).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "one" {
		t.Fatalf("name = %q", name)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO items(id,name) VALUES(?,?)`, 2, "two"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO items(id,name) VALUES(?,?)`, 3, "three"); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM items`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("count = %d", count)
	}
}

func TestNormalizeValuePreservesNumericDriverTypes(t *testing.T) {
	if value := normalizeValue("count", "integer", json.Number("42")); value != int64(42) {
		t.Fatalf("integer = %#v (%T)", value, value)
	}
	if value := normalizeValue("ratio", "real", json.Number("3.25")); value != float64(3.25) {
		t.Fatalf("real = %#v (%T)", value, value)
	}
	value := normalizeValue("payload", "blob", "AAEC/w==")
	bytes, ok := value.([]byte)
	if !ok || string(bytes) != string([]byte{0, 1, 2, 255}) {
		t.Fatalf("blob = %#v (%T)", value, value)
	}
}

func TestColumnTypeScanTypesCoverSQLiteAffinities(t *testing.T) {
	testRows := &rows{
		columns: []string{"id", "amount", "enabled", "payload", "name", "created_date", "custom"},
		types:   []string{"BIGINT", "DECIMAL(20,6)", "BOOLEAN", "VARBINARY(255)", "VARCHAR(255)", "DATETIME(9)", "GEOGRAPHY"},
	}
	want := []any{int64(0), float64(0), false, []byte(nil), "", time.Time{}, new(any)}
	for index, expected := range want {
		got := testRows.ColumnTypeScanType(index)
		if index == len(want)-1 {
			if got.Kind() != reflect.Interface {
				t.Fatalf("type %d = %v, want interface", index, got)
			}
			continue
		}
		if got != reflect.TypeOf(expected) {
			t.Fatalf("type %d = %v, want %v", index, got, reflect.TypeOf(expected))
		}
	}
}

func TestParseTimeCoversCommonDatabaseFormats(t *testing.T) {
	values := []string{
		"2026-11-25T01:02:03.123456789",
		"2026-11-25 01:02:03.123456789 +0800 CST",
		"2026-11-25 01:02:03 +0800",
		"Tue, 25 Nov 2026 01:02:03 +0800",
		"01:02:03.123456789",
	}
	for _, value := range values {
		if _, ok := parseTime(value); !ok {
			t.Fatalf("parseTime(%q) failed", value)
		}
	}
}

func TestDriverScansRQLiteDateTextIntoTime(t *testing.T) {
	gormDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	backend, err := gormDB.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer backend.Close()
	server := httptest.NewServer(fakeRQLiteHandler(t, backend))
	defer server.Close()

	db, err := Open([]string{server.URL}, 0, "", "", "strong")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	client, err := gorm.Open(sqlite.Dialector{Conn: db}, &gorm.Config{SkipDefaultTransaction: true})
	if err != nil {
		t.Fatal(err)
	}
	type record struct {
		ID          int       `gorm:"primaryKey"`
		CreatedDate time.Time `gorm:"column:created_date;not null"`
		UpdatedDate time.Time `gorm:"column:updated_date"`
	}
	if err := client.AutoMigrate(&record{}); err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, time.November, 24, 10, 11, 12, 345000000, time.FixedZone("CST", 8*60*60))
	if err := client.Create(&record{ID: 1, CreatedDate: want, UpdatedDate: want}).Error; err != nil {
		t.Fatal(err)
	}
	var got record
	if err := client.First(&got, 1).Error; err != nil {
		t.Fatal(err)
	}
	if !got.CreatedDate.Equal(want) || !got.UpdatedDate.Equal(want) {
		t.Fatalf("dates = %s/%s, want %s", got.CreatedDate, got.UpdatedDate, want)
	}
}

func fakeRQLiteHandler(t *testing.T, db *sql.DB) http.Handler {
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
			query, args := decodeStatement(t, raw)
			if r.URL.Path == "/db/query" {
				rows, err := db.QueryContext(r.Context(), query, args...)
				if err != nil {
					results = append(results, map[string]any{"error": err.Error()})
					continue
				}
				columns, _ := rows.Columns()
				columnTypes, _ := rows.ColumnTypes()
				types := make([]string, len(columnTypes))
				for index, columnType := range columnTypes {
					types[index] = columnType.DatabaseTypeName()
				}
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
				results = append(results, map[string]any{"columns": columns, "types": types, "values": values})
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

func decodeStatement(t *testing.T, raw json.RawMessage) (string, []any) {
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
