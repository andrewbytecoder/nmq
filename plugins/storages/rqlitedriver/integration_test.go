package rqlitedriver

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

const integrationURLEnv = "NCP_RQLITE_INTEGRATION_URL"

func TestRQLiteIntegrationCompatibility(t *testing.T) {
	endpoint := strings.TrimSpace(os.Getenv(integrationURLEnv))
	if endpoint == "" {
		t.Skipf("set %s to run against a real rqlited", integrationURLEnv)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	db, err := Open([]string{endpoint}, 10*time.Second, "", "", "strong")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ready check: %v", err)
	}
	cleanupCompatibilityTables(t, ctx, db)

	table := fmt.Sprintf("ncp_rqlite_compat_%d", time.Now().UnixNano())
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`CREATE TABLE %s (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		text_value TEXT NOT NULL,
		integer_value INTEGER NOT NULL,
		real_value REAL NOT NULL,
		bool_value BOOLEAN NOT NULL,
		blob_value BLOB,
		nullable_value TEXT,
		created_date DATETIME NOT NULL,
		updated_at TIMESTAMP,
		date_only DATE,
		tiny_value TINYINT,
		big_value BIGINT,
		numeric_value NUMERIC,
		decimal_value DECIMAL(20,6),
		double_value DOUBLE PRECISION,
		char_value CHAR(16),
		varchar_value VARCHAR(255),
		clob_value CLOB,
		json_value JSON,
		uuid_value UUID,
		binary_value VARBINARY(255),
		time_value TIME,
		datetime_precision DATETIME(9),
		timestamp_tz TIMESTAMP WITH TIME ZONE
	)`, table)); err != nil {
		t.Fatalf("create compatibility table: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if _, err := db.ExecContext(cleanupCtx, "DROP TABLE IF EXISTS "+table); err != nil {
			t.Errorf("drop compatibility table %s: %v", table, err)
		}
		if err := db.Close(); err != nil {
			t.Errorf("close integration database: %v", err)
		}
	})

	t.Run("parameterized scalar and metadata", func(t *testing.T) {
		wantTime := time.Date(2026, time.November, 25, 8, 9, 10, 123456789, time.FixedZone("CST", 8*60*60))
		result, err := db.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s
			(text_value,integer_value,real_value,bool_value,blob_value,nullable_value,created_date,updated_at,date_only)
			VALUES(?,?,?,?,?,?,?,?,?)`, table),
			"quoted ' text ?", int64(42), 3.25, true, []byte{0, 1, 2, 255}, sql.NullString{}, wantTime, wantTime, "2026-11-25")
		if err != nil {
			t.Fatal(err)
		}
		if affected, err := result.RowsAffected(); err != nil || affected != 1 {
			t.Fatalf("rows affected = %d, %v", affected, err)
		}
		var (
			textValue string
			integer   int64
			real      float64
			boolean   bool
			blob      []byte
			nullable  sql.NullString
			created   time.Time
			updated   time.Time
			dateOnly  time.Time
		)
		row := db.QueryRowContext(ctx, fmt.Sprintf(`SELECT text_value,integer_value,real_value,bool_value,
			blob_value,nullable_value,created_date,updated_at,date_only FROM %s WHERE id=1`, table))
		if err := row.Scan(&textValue, &integer, &real, &boolean, &blob, &nullable, &created, &updated, &dateOnly); err != nil {
			t.Fatal(err)
		}
		if textValue != "quoted ' text ?" || integer != 42 || real != 3.25 || !boolean ||
			string(blob) != string([]byte{0, 1, 2, 255}) || nullable.Valid ||
			!created.Equal(wantTime) || !updated.Equal(wantTime) || dateOnly.Format("2006-01-02") != "2026-11-25" {
			t.Fatalf("round trip mismatch: text=%q int=%d real=%v bool=%v blob=%v null=%#v dates=%s/%s/%s",
				textValue, integer, real, boolean, blob, nullable, created, updated, dateOnly)
		}

		rows, err := db.QueryContext(ctx, fmt.Sprintf("SELECT integer_value,real_value,created_date FROM %s LIMIT 1", table))
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		types, err := rows.ColumnTypes()
		if err != nil {
			t.Fatal(err)
		}
		if len(types) != 3 || types[0].DatabaseTypeName() != "INTEGER" || types[1].DatabaseTypeName() != "REAL" ||
			types[2].DatabaseTypeName() != "DATETIME" {
			t.Fatalf("column types = %#v", types)
		}
	})

	t.Run("extended declared types", func(t *testing.T) {
		const uuid = "123e4567-e89b-12d3-a456-426614174000"
		const jsonValue = `{"enabled":true,"count":2}`
		if _, err := db.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s
			(id,text_value,integer_value,real_value,bool_value,created_date,
			tiny_value,big_value,numeric_value,decimal_value,double_value,char_value,varchar_value,
			clob_value,json_value,uuid_value,binary_value,time_value,datetime_precision,timestamp_tz)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, table),
			50, "extended", 1, 1, true, time.Now(),
			int8(-8), int64(9223372036854775806), 12.5, 12345.678901, 7.25, "char", "varchar",
			"large text", jsonValue, uuid, []byte{4, 5, 6, 255}, "12:34:56.123456789",
			"2026-11-25T01:02:03.123456789", "2026-11-25T01:02:03.123456789+08:00"); err != nil {
			t.Fatal(err)
		}
		var (
			tiny, big                  int64
			numeric, decimal, double   float64
			char, varchar, clob, json  string
			gotUUID                    string
			binary                     []byte
			timeValue, datetime, stamp time.Time
		)
		query := fmt.Sprintf(`SELECT tiny_value,big_value,numeric_value,decimal_value,double_value,
			char_value,varchar_value,clob_value,json_value,uuid_value,binary_value,time_value,
			datetime_precision,timestamp_tz FROM %s WHERE id=50`, table)
		if err := db.QueryRowContext(ctx, query).Scan(&tiny, &big, &numeric, &decimal, &double,
			&char, &varchar, &clob, &json, &gotUUID, &binary, &timeValue, &datetime, &stamp); err != nil {
			t.Fatal(err)
		}
		if tiny != -8 || big != 9223372036854775806 || numeric != 12.5 || decimal != 12345.678901 ||
			double != 7.25 || char != "char" || varchar != "varchar" || clob != "large text" ||
			json != jsonValue || gotUUID != uuid || string(binary) != string([]byte{4, 5, 6, 255}) ||
			timeValue.Hour() != 12 || timeValue.Minute() != 34 || timeValue.Second() != 56 ||
			datetime.Nanosecond() != 123456789 || stamp.Format(time.RFC3339Nano) != "2026-11-25T01:02:03.123456789+08:00" {
			t.Fatalf("extended round trip mismatch: tiny=%d big=%d numeric=%v decimal=%v double=%v text=%q/%q/%q json=%q uuid=%q binary=%v times=%s/%s/%s",
				tiny, big, numeric, decimal, double, char, varchar, clob, json, gotUUID, binary, timeValue, datetime, stamp)
		}
	})

	t.Run("time formats", func(t *testing.T) {
		formats := []struct {
			value string
			want  time.Time
		}{
			{"2026-11-24T19:18:39.699057426+08:00", time.Date(2026, 11, 24, 19, 18, 39, 699057426, time.FixedZone("CST", 8*60*60))},
			{"2026-11-25 01:02:03.123456789", time.Date(2026, 11, 25, 1, 2, 3, 123456789, time.UTC)},
			{"2026-11-25 01:02:03+08:00", time.Date(2026, 11, 25, 1, 2, 3, 0, time.FixedZone("CST", 8*60*60))},
			{"2026-11-25", time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)},
			{"0001-01-01T00:00:00Z", time.Time{}},
			{"0000-00-00 00:00:00", time.Time{}},
		}
		for index, item := range formats {
			id := index + 100
			if _, err := db.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s
				(id,text_value,integer_value,real_value,bool_value,created_date) VALUES(?,?,?,?,?,?)`, table),
				id, "time", 0, 0, false, item.value); err != nil {
				t.Fatalf("insert %q: %v", item.value, err)
			}
			var got time.Time
			if err := db.QueryRowContext(ctx, fmt.Sprintf("SELECT created_date FROM %s WHERE id=?", table), id).Scan(&got); err != nil {
				t.Fatalf("scan %q: %v", item.value, err)
			}
			if !got.Equal(item.want) {
				t.Fatalf("scan %q = %s, want %s", item.value, got, item.want)
			}
		}
	})

	t.Run("prepared statements and empty result", func(t *testing.T) {
		stmt, err := db.PrepareContext(ctx, fmt.Sprintf(`INSERT INTO %s
			(id,text_value,integer_value,real_value,bool_value,created_date) VALUES(?,?,?,?,?,?)`, table))
		if err != nil {
			t.Fatal(err)
		}
		defer stmt.Close()
		if _, err := stmt.ExecContext(ctx, 200, "prepared", 7, 1.5, false, time.Now()); err != nil {
			t.Fatal(err)
		}
		var value string
		if err := db.QueryRowContext(ctx, fmt.Sprintf("SELECT text_value FROM %s WHERE id=-1", table)).Scan(&value); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("empty query error = %v", err)
		}
	})

	t.Run("transaction commit rollback and atomic failure", func(t *testing.T) {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range []int{300, 301} {
			if _, err := tx.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s
				(id,text_value,integer_value,real_value,bool_value,created_date) VALUES(?,?,?,?,?,?)`, table),
				id, "commit", id, 0, true, time.Now()); err != nil {
				t.Fatal(err)
			}
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}

		tx, err = db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s
			(id,text_value,integer_value,real_value,bool_value,created_date) VALUES(?,?,?,?,?,?)`, table),
			302, "rollback", 302, 0, true, time.Now()); err != nil {
			t.Fatal(err)
		}
		if err := tx.Rollback(); err != nil {
			t.Fatal(err)
		}

		var count int
		if err := db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id BETWEEN 300 AND 302", table)).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 2 {
			t.Fatalf("committed/rolled back row count = %d, want 2", count)
		}

		tx, err = db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = tx.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s
			(id,text_value,integer_value,real_value,bool_value,created_date) VALUES(?,?,?,?,?,?)`, table),
			303, "atomic", 303, 0, true, time.Now())
		_, _ = tx.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s
			(id,text_value,integer_value,real_value,bool_value,created_date) VALUES(?,?,?,?,?,?)`, table),
			300, "duplicate", 300, 0, true, time.Now())
		if err := tx.Commit(); err == nil {
			t.Fatal("atomic transaction constraint error was not returned")
		}
		if err := db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id=303", table)).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("failed transaction committed %d rows", count)
		}
	})

	t.Run("gorm and existing topology model", func(t *testing.T) {
		client, err := gorm.Open(sqlite.Dialector{Conn: db}, &gorm.Config{SkipDefaultTransaction: true})
		if err != nil {
			t.Fatal(err)
		}
		type record struct {
			ID           int       `gorm:"column:id;primaryKey"`
			TextValue    string    `gorm:"column:text_value"`
			IntegerValue int64     `gorm:"column:integer_value"`
			RealValue    float64   `gorm:"column:real_value"`
			BoolValue    bool      `gorm:"column:bool_value"`
			CreatedDate  time.Time `gorm:"column:created_date"`
		}
		want := time.Now().Round(0)
		input := record{ID: 400, TextValue: "gorm", IntegerValue: 400, RealValue: 4.5, BoolValue: true, CreatedDate: want}
		if err := client.Table(table).Create(&input).Error; err != nil {
			t.Fatal(err)
		}
		var got record
		if err := client.Table(table).First(&got, 400).Error; err != nil {
			t.Fatal(err)
		}
		if got.TextValue != input.TextValue || got.IntegerValue != input.IntegerValue || !got.CreatedDate.Equal(want) {
			t.Fatalf("GORM row = %#v, want %#v", got, input)
		}

		var topologies []model.TopoInfo
		if err := client.Table("top_info").Order("id").Limit(100).Find(&topologies).Error; err != nil {
			t.Fatalf("scan existing top_info into model.TopoInfo: %v", err)
		}
		for _, topology := range topologies {
			if topology.CreatedDate.IsZero() {
				t.Fatalf("topology %d/%s has zero created_date", topology.ID, topology.ProductID)
			}
		}
	})

	t.Run("all persisted NCP models", func(t *testing.T) {
		client, err := gorm.Open(sqlite.Dialector{Conn: db}, &gorm.Config{SkipDefaultTransaction: true})
		if err != nil {
			t.Fatal(err)
		}
		cases := []struct {
			name string
			scan func() error
		}{
			{"product info", func() error { var rows []model.ProductInfo; return client.Limit(100).Find(&rows).Error }},
			{"extend menu", func() error { var rows []model.ExtendMenu; return client.Limit(100).Find(&rows).Error }},
			{"role info", func() error { var rows []model.RoleInfo; return client.Limit(100).Find(&rows).Error }},
			{"role resource relation", func() error { var rows []model.RoleResourceRelation; return client.Limit(100).Find(&rows).Error }},
			{"IDC info", func() error { var rows []model.IdcInfo; return client.Limit(100).Find(&rows).Error }},
			{"deploy IP", func() error { var rows []model.DeployIpInfo; return client.Limit(100).Find(&rows).Error }},
			{"deploy port", func() error { var rows []model.DeployPort; return client.Limit(100).Find(&rows).Error }},
			{"topology", func() error { var rows []model.TopoInfo; return client.Limit(100).Find(&rows).Error }},
			{"operation log", func() error { var rows []model.OperateLog; return client.Limit(100).Find(&rows).Error }},
			{"service group management", func() error { var rows []model.ServiceGroupMng; return client.Limit(100).Find(&rows).Error }},
			{"configuration data", func() error { var rows []model.ConfigDataInfo; return client.Limit(100).Find(&rows).Error }},
			{"product version", func() error { var rows []model.ProductVersionInfo; return client.Limit(100).Find(&rows).Error }},
			{"product package", func() error { var rows []model.ProductPkgInfo; return client.Limit(100).Find(&rows).Error }},
			{"system parameter", func() error { var rows []model.SystemParam; return client.Limit(100).Find(&rows).Error }},
			{"deploy micro port", func() error { var rows []model.DeployMicroPort; return client.Limit(100).Find(&rows).Error }},
			{"service group info", func() error { var rows []model.ServiceGroupInfo; return client.Limit(100).Find(&rows).Error }},
			{"deploy file", func() error { var rows []model.DeployFileInfo; return client.Limit(100).Find(&rows).Error }},
			{"image publish checkpoint", func() error { var rows []model.ImagePublishCheckpoint; return client.Limit(100).Find(&rows).Error }},
			{"certificate", func() error { var rows []model.CertInfo; return client.Limit(100).Find(&rows).Error }},
			{"configuration registration", func() error { var rows []model.ConfigRegInfo; return client.Limit(100).Find(&rows).Error }},
		}
		for _, item := range cases {
			t.Run(item.name, func(t *testing.T) {
				if err := item.scan(); err != nil {
					t.Fatal(err)
				}
			})
		}
	})

	t.Run("errors context and consistency modes", func(t *testing.T) {
		if _, err := db.ExecContext(ctx, "INSERT INTO table_that_does_not_exist(value) VALUES(?)", 1); err == nil {
			t.Fatal("execute statement error was not promoted")
		}
		if err := db.QueryRowContext(ctx, "SELECT * FROM table_that_does_not_exist").Scan(new(any)); err == nil {
			t.Fatal("query statement error was not promoted")
		}
		cancelled, cancelNow := context.WithCancel(context.Background())
		cancelNow()
		if err := db.QueryRowContext(cancelled, "SELECT 1").Scan(new(int)); !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled query error = %v", err)
		}
		for _, consistency := range []string{"none", "weak", "strong", "linearizable", "auto"} {
			t.Run(consistency, func(t *testing.T) {
				modeDB, err := Open([]string{endpoint}, 10*time.Second, "", "", consistency)
				if err != nil {
					t.Fatal(err)
				}
				defer modeDB.Close()
				var one int
				if err := modeDB.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
					t.Fatalf("SELECT 1 = %d, %v", one, err)
				}
			})
		}
	})
}

func cleanupCompatibilityTables(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()
	rows, err := db.QueryContext(ctx, `SELECT name FROM sqlite_master
		WHERE type='table' AND name LIKE 'ncp_rqlite_compat_%'`)
	if err != nil {
		t.Fatalf("list stale compatibility tables: %v", err)
	}
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			_ = rows.Close()
			t.Fatalf("scan stale compatibility table: %v", err)
		}
		names = append(names, name)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("close stale compatibility table rows: %v", err)
	}
	for _, name := range names {
		if !strings.HasPrefix(name, "ncp_rqlite_compat_") {
			t.Fatalf("refuse to drop unexpected table %q", name)
		}
		if _, err := db.ExecContext(ctx, "DROP TABLE IF EXISTS "+name); err != nil {
			t.Fatalf("drop stale compatibility table %s: %v", name, err)
		}
	}
}
