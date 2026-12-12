package rqlitedriver

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"time"

	dpcore "github.com/andrewbytecoder/nmq/interfaces/dpcore"
	rqlitehttp "github.com/rqlite/rqlite-go-http"
)

type Connector struct {
	client      *rqlitehttp.Client
	consistency rqlitehttp.ReadConsistencyLevel
}

func NewUnavailableDB() *sql.DB { return sql.OpenDB(unavailableConnector{}) }

type unavailableConnector struct{}

func (unavailableConnector) Connect(context.Context) (driver.Conn, error) {
	return unavailableConn{}, nil
}
func (unavailableConnector) Driver() driver.Driver { return unavailableDriver{} }

type unavailableDriver struct{}

func (unavailableDriver) Open(string) (driver.Conn, error) { return unavailableConn{}, nil }

type unavailableConn struct{}

func (unavailableConn) Prepare(string) (driver.Stmt, error) { return nil, dpcore.ErrStorageNotReady }
func (unavailableConn) Close() error                        { return nil }
func (unavailableConn) Begin() (driver.Tx, error)           { return nil, dpcore.ErrStorageNotReady }
func (unavailableConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error) {
	return nil, dpcore.ErrStorageNotReady
}
func (unavailableConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	if strings.EqualFold(strings.TrimSpace(query), "select sqlite_version()") {
		return &rows{columns: []string{"sqlite_version()"}, values: [][]any{{"3.34.0"}}}, nil
	}
	return nil, dpcore.ErrStorageNotReady
}

func Open(addresses []string, timeout time.Duration, username, password, consistency string) (*sql.DB, error) {
	if len(addresses) == 0 {
		return nil, errors.New("rqlite requires at least one HTTP address")
	}
	clientHTTP := &http.Client{Timeout: timeout}
	var client *rqlitehttp.Client
	var err error
	if len(addresses) == 1 {
		client, err = rqlitehttp.NewClient(addresses[0], clientHTTP)
	} else {
		client, err = rqlitehttp.NewRoundRobinClient(addresses, func(target *url.URL) bool {
			request, requestErr := http.NewRequest(http.MethodGet, target.String()+"/readyz", nil)
			if requestErr != nil {
				return false
			}
			response, requestErr := clientHTTP.Do(request)
			if requestErr != nil {
				return false
			}
			_ = response.Body.Close()
			return response.StatusCode == http.StatusOK
		}, 5*time.Second, clientHTTP)
	}
	if err != nil {
		return nil, err
	}
	client.PromoteErrors(true)
	if username != "" || password != "" {
		client.SetBasicAuth(username, password)
	}
	return sql.OpenDB(&Connector{client: client, consistency: readConsistency(consistency)}), nil
}

func (c *Connector) Connect(context.Context) (driver.Conn, error) {
	return &conn{client: c.client, consistency: c.consistency}, nil
}

func (c *Connector) Driver() driver.Driver { return connectorDriver{connector: c} }

type connectorDriver struct{ connector *Connector }

func (d connectorDriver) Open(string) (driver.Conn, error) {
	return d.connector.Connect(context.Background())
}

type conn struct {
	client      *rqlitehttp.Client
	consistency rqlitehttp.ReadConsistencyLevel
	mu          sync.Mutex
	tx          *transaction
}

func (c *conn) Prepare(query string) (driver.Stmt, error) { return &stmt{conn: c, query: query}, nil }
func (c *conn) Close() error                              { return nil }

func (c *conn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *conn) BeginTx(_ context.Context, _ driver.TxOptions) (driver.Tx, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.tx != nil {
		return nil, errors.New("rqlite transaction already active on connection")
	}
	tx := &transaction{conn: c}
	c.tx = tx
	return tx, nil
}

func (c *conn) Ping(ctx context.Context) error {
	_, err := c.client.Ready(ctx, &rqlitehttp.ReadyOptions{Sync: true, Timeout: 5 * time.Second})
	return err
}

func (c *conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	params := namedValues(args)
	c.mu.Lock()
	if c.tx != nil {
		c.tx.statements = append(c.tx.statements, statement(query, params))
		c.mu.Unlock()
		return result{}, nil
	}
	c.mu.Unlock()
	response, err := c.client.ExecuteSingle(ctx, query, params...)
	if err != nil {
		return nil, err
	}
	if err := response.Err(); err != nil {
		return nil, err
	}
	if len(response.Results) == 0 {
		return result{}, nil
	}
	item := response.Results[0]
	return result{lastInsertID: item.LastInsertID, rowsAffected: item.RowsAffected}, nil
}

func (c *conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if strings.EqualFold(strings.TrimSpace(query), "select sqlite_version()") {
		return &rows{columns: []string{"sqlite_version()"}, values: [][]any{{"3.34.0"}}}, nil
	}
	statement, err := rqlitehttp.NewSQLStatement(query, namedValues(args)...)
	if err != nil {
		return nil, err
	}
	response, err := c.client.Query(ctx, rqlitehttp.SQLStatements{statement}, &rqlitehttp.QueryOptions{Level: c.consistency})
	if err != nil {
		return nil, err
	}
	if err := response.Err(); err != nil {
		return nil, err
	}
	items := response.GetQueryResults()
	if len(items) == 0 {
		return &rows{}, nil
	}
	return &rows{columns: items[0].Columns, types: items[0].Types, values: items[0].Values}, nil
}

// Let database/sql apply driver.DefaultParameterConverter. This preserves the
// standard integer/float conversions and invokes driver.Valuer for nullable or
// domain-specific values before the parameters are JSON-encoded for rqlite.
func (c *conn) CheckNamedValue(*driver.NamedValue) error { return driver.ErrSkip }

type stmt struct {
	conn  *conn
	query string
}

func (s *stmt) Close() error  { return nil }
func (s *stmt) NumInput() int { return -1 }
func (s *stmt) Exec(args []driver.Value) (driver.Result, error) {
	return s.conn.ExecContext(context.Background(), s.query, valuesToNamed(args))
}
func (s *stmt) Query(args []driver.Value) (driver.Rows, error) {
	return s.conn.QueryContext(context.Background(), s.query, valuesToNamed(args))
}

type transaction struct {
	conn       *conn
	statements rqlitehttp.SQLStatements
	done       bool
}

func (t *transaction) Commit() error {
	t.conn.mu.Lock()
	if t.done || t.conn.tx != t {
		t.conn.mu.Unlock()
		return errors.New("rqlite transaction is not active")
	}
	t.done = true
	t.conn.tx = nil
	statements := append(rqlitehttp.SQLStatements(nil), t.statements...)
	t.conn.mu.Unlock()
	if len(statements) == 0 {
		return nil
	}
	response, err := t.conn.client.Execute(context.Background(), statements, &rqlitehttp.ExecuteOptions{Transaction: true})
	if err != nil {
		return err
	}
	return response.Err()
}

func (t *transaction) Rollback() error {
	t.conn.mu.Lock()
	defer t.conn.mu.Unlock()
	if t.done {
		return nil
	}
	t.done = true
	if t.conn.tx == t {
		t.conn.tx = nil
	}
	return nil
}

type result struct{ lastInsertID, rowsAffected int64 }

func (r result) LastInsertId() (int64, error) { return r.lastInsertID, nil }
func (r result) RowsAffected() (int64, error) { return r.rowsAffected, nil }

type rows struct {
	columns []string
	types   []string
	values  [][]any
	index   int
}

func (r *rows) Columns() []string { return r.columns }
func (r *rows) Close() error      { return nil }
func (r *rows) Next(dest []driver.Value) error {
	if r.index >= len(r.values) {
		return io.EOF
	}
	for index := range dest {
		if index < len(r.values[r.index]) {
			columnName := ""
			if index < len(r.columns) {
				columnName = r.columns[index]
			}
			databaseType := ""
			if index < len(r.types) {
				databaseType = r.types[index]
			}
			dest[index] = normalizeValue(columnName, databaseType, r.values[r.index][index])
		}
	}
	r.index++
	return nil
}

func (r *rows) ColumnTypeDatabaseTypeName(index int) string {
	if index < 0 || index >= len(r.types) {
		return ""
	}
	return strings.ToUpper(r.types[index])
}

func (r *rows) ColumnTypeScanType(index int) reflect.Type {
	if index < 0 || index >= len(r.columns) {
		return reflect.TypeOf(new(any)).Elem()
	}
	typeName := baseDatabaseType(r.ColumnTypeDatabaseTypeName(index))
	if isTimeColumn(r.columns[index], typeName) {
		return reflect.TypeOf(time.Time{})
	}
	switch {
	case isIntegerType(typeName):
		return reflect.TypeOf(int64(0))
	case isRealType(typeName):
		return reflect.TypeOf(float64(0))
	case isBooleanType(typeName):
		return reflect.TypeOf(false)
	case isBinaryType(typeName):
		return reflect.TypeOf([]byte(nil))
	case isTextType(typeName):
		return reflect.TypeOf("")
	}
	return reflect.TypeOf(new(any)).Elem()
}

func statement(query string, args []any) *rqlitehttp.SQLStatement {
	return &rqlitehttp.SQLStatement{SQL: query, PositionalParams: args}
}

func namedValues(values []driver.NamedValue) []any {
	result := make([]any, len(values))
	for index, value := range values {
		result[index] = value.Value
	}
	return result
}

func valuesToNamed(values []driver.Value) []driver.NamedValue {
	result := make([]driver.NamedValue, len(values))
	for index, value := range values {
		result[index] = driver.NamedValue{Ordinal: index + 1, Value: value}
	}
	return result
}

func normalizeValue(columnName, databaseType string, value any) driver.Value {
	switch typed := value.(type) {
	case json.Number:
		if integer, err := typed.Int64(); err == nil {
			return integer
		}
		if decimal, err := typed.Float64(); err == nil {
			return decimal
		}
		return typed.String()
	case string:
		if isBinaryType(baseDatabaseType(databaseType)) {
			if decoded, err := base64.StdEncoding.DecodeString(typed); err == nil {
				return decoded
			}
		}
		if isTimeColumn(columnName, databaseType) {
			if parsed, ok := parseTime(typed); ok {
				return parsed
			}
		}
		return typed
	case nil, int64, float64, bool, []byte, time.Time:
		return typed
	case fmt.Stringer:
		return typed.String()
	default:
		return fmt.Sprint(value)
	}
}

func isTimeColumn(columnName, databaseType string) bool {
	switch baseDatabaseType(databaseType) {
	case "date", "time", "datetime", "datetime2", "smalldatetime", "timestamp", "timestamptz",
		"timestamp with time zone", "timestamp without time zone":
		return true
	}
	name := strings.ToLower(strings.TrimSpace(columnName))
	return strings.HasSuffix(name, "_date") || strings.HasSuffix(name, "_time") ||
		strings.HasSuffix(name, "_at")
}

func baseDatabaseType(value string) string {
	value = strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(value)), " "))
	if index := strings.IndexByte(value, '('); index >= 0 {
		value = strings.TrimSpace(value[:index])
	}
	return value
}

func isIntegerType(value string) bool {
	switch baseDatabaseType(value) {
	case "int", "integer", "tinyint", "smallint", "mediumint", "bigint", "unsigned big int", "int2", "int8":
		return true
	default:
		return false
	}
}

func isRealType(value string) bool {
	switch baseDatabaseType(value) {
	case "real", "double", "double precision", "float", "numeric", "decimal", "money", "smallmoney":
		return true
	default:
		return false
	}
}

func isBooleanType(value string) bool {
	switch baseDatabaseType(value) {
	case "bool", "boolean", "bit":
		return true
	default:
		return false
	}
}

func isBinaryType(value string) bool {
	switch baseDatabaseType(value) {
	case "blob", "binary", "varbinary", "bytea":
		return true
	default:
		return false
	}
}

func isTextType(value string) bool {
	switch baseDatabaseType(value) {
	case "char", "character", "varchar", "varying character", "character varying", "nchar", "native character", "nvarchar",
		"text", "clob", "json", "jsonb", "uuid":
		return true
	default:
		return false
	}
}

func parseTime(value string) (time.Time, bool) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return time.Time{}, false
	}
	// SQLite 的零值时间（如 "0000-00-00 00:00:00"）月/日为 0，time.Parse 无法解析，
	// 这里识别为 Go 零值 time.Time 返回，避免 Scan 到 time.Time 字段时报错
	if isZeroTimeString(trimmed) {
		return time.Time{}, true
	}
	formats := [...]string{
		time.RFC3339Nano,
		time.RFC1123Z,
		time.RFC1123,
		"2006-01-02T15:04:05.999999999",
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999 -0700 MST",
		"2006-01-02 15:04:05.999999999 -0700",
		"2006-01-02 15:04:05.999999999 MST",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05 -0700 MST",
		"2006-01-02 15:04:05 -0700",
		"2006-01-02 15:04:05 MST",
		"2006-01-02 15:04:05",
		"2006-01-02",
		"15:04:05.999999999Z07:00",
		"15:04:05.999999999",
		"15:04:05",
	}
	for _, format := range formats {
		if parsed, err := time.Parse(format, trimmed); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

// isZeroTimeString 判断是否为 SQLite 零值时间字符串（"0000-00-00" 及其带时间部分的变体）
func isZeroTimeString(value string) bool {
	if !strings.HasPrefix(value, "0000-00-00") {
		return false
	}
	rest := strings.TrimSpace(strings.TrimPrefix(value, "0000-00-00"))
	return rest == "" || strings.HasPrefix(rest, "00:00:00") || strings.HasPrefix(rest, "T00:00:00")
}

func readConsistency(value string) rqlitehttp.ReadConsistencyLevel {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "none":
		return rqlitehttp.ReadConsistencyLevelNone
	case "weak":
		return rqlitehttp.ReadConsistencyLevelWeak
	case "linearizable":
		return rqlitehttp.ReadConsistencyLevelLinearizable
	case "auto":
		return rqlitehttp.ReadConsistencyLevelAuto
	default:
		return rqlitehttp.ReadConsistencyLevelStrong
	}
}

var (
	_ driver.Connector                      = (*Connector)(nil)
	_ driver.Conn                           = (*conn)(nil)
	_ driver.ConnBeginTx                    = (*conn)(nil)
	_ driver.ExecerContext                  = (*conn)(nil)
	_ driver.QueryerContext                 = (*conn)(nil)
	_ driver.Pinger                         = (*conn)(nil)
	_ driver.NamedValueChecker              = (*conn)(nil)
	_ driver.RowsColumnTypeDatabaseTypeName = (*rows)(nil)
	_ driver.RowsColumnTypeScanType         = (*rows)(nil)
)
