package model

import (
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// FilterMng's "in" operator must generate "IN (?,?)" with one bound var per
// element. Falling through to the default "=" branch produces
// "= (?,?)", which SQLite rejects with "row value misused".
func TestFilterMngInOperatorBuildsInClause(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		op       string
		value    any
		wantSQL  string
		wantVars []any
	}{
		{"lowercase in with []string", "in", []string{"MASTER", "NODE"},
			"IN (?,?)", []any{"MASTER", "NODE"}},
		{"uppercase IN with []string", "IN", []string{"VipAddr", "Vip2Addr"},
			"IN (?,?)", []any{"VipAddr", "Vip2Addr"}},
		{"in with []int", "in", []int{11, 34, 45},
			"IN (?,?,?)", []any{11, 34, 45}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dry := db.Session(&gorm.Session{DryRun: true})
			result := NewFilterMng().AddFilterByParam("node_type", tc.value, tc.op).
				ApplyFilters(dry.Table("top_info")).Find(&[]struct{}{})
			if result.Error != nil {
				t.Fatalf("build query: %v", result.Error)
			}
			sql := result.Statement.SQL.String()
			if !strings.Contains(sql, tc.wantSQL) {
				t.Fatalf("SQL = %s, want to contain %q", sql, tc.wantSQL)
			}
			if strings.Contains(sql, "= (?,?)") {
				t.Fatalf("SQL = %s, \"in\" fell through to the default \"=\" branch", sql)
			}
			if len(result.Statement.Vars) != len(tc.wantVars) {
				t.Fatalf("vars = %#v, want %#v", result.Statement.Vars, tc.wantVars)
			}
			for index, want := range tc.wantVars {
				if result.Statement.Vars[index] != want {
					t.Fatalf("vars = %#v, want %#v", result.Statement.Vars, tc.wantVars)
				}
			}
		})
	}
}
