package storage

import (
	"errors"
	"reflect"
	"strings"

	"github.com/andrewbytecoder/nmq/interfaces"
	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	ncp "github.com/andrewbytecoder/nmq/interfaces/nmq"
	"github.com/andrewbytecoder/nmq/internal/config"
	dpcorestorage "github.com/andrewbytecoder/nmq/plugins/storages/repository"
	"go.uber.org/zap"
	"gorm.io/gorm/schema"
)

var ErrSQLiteTableNotFound = errors.New("sqlite table not found")

type SqliteTableProvider struct {
	services ncp.ServiceResolver
	log      *zap.Logger
}

type managedTableQuery struct {
	sample  any
	typeTag string
	countFn func() (int64, error)
}
type SQLiteTableSummary struct {
	Name         string   `json:"name"`
	Type         string   `json:"type"`
	RowCount     int64    `json:"rowCount"`
	ColumnCount  int      `json:"columnCount"`
	PrimaryKeys  []string `json:"primaryKeys"`
	PrimaryCount int      `json:"primaryCount"`
}

type SQLiteTableDetail struct {
	Name        string           `json:"name"`
	Type        string           `json:"type"`
	Columns     []string         `json:"columns"`
	PrimaryKeys []string         `json:"primaryKeys"`
	Rows        []map[string]any `json:"rows"`
	RowCount    int64            `json:"rowCount"`
	Page        int              `json:"page"`
	PerPage     int              `json:"perPage"`
}

type SQLiteTableProvider interface {
	ListSQLiteTables() ([]SQLiteTableSummary, error)
	GetSQLiteTable(name string, page int, perPage int) (SQLiteTableDetail, error)
}

type sqliteTableReader interface {
	ReadSQLiteTable(tableName string, page int, perPage int) ([]string, []map[string]any, int64, error)
}

func NewSQLiteTableProvider(services ncp.ServiceResolver, log *zap.Logger) *SqliteTableProvider {
	if log == nil {
		log = zap.NewNop()
	}

	return &SqliteTableProvider{
		services: services,
		log:      log,
	}
}

func (p *SqliteTableProvider) ListSQLiteTables() ([]SQLiteTableSummary, error) {
	queries, err := p.managedTableQueries()
	if err != nil {
		return nil, err
	}

	items := make([]SQLiteTableSummary, 0, len(queries))
	for _, query := range queries {
		summary, err := buildManagedTableSummary(query)
		if err != nil {
			return nil, err
		}
		items = append(items, summary)
	}

	return items, nil
}

func (p *SqliteTableProvider) GetSQLiteTable(name string, page int, perPage int) (SQLiteTableDetail, error) {
	queries, err := p.managedTableQueries()
	if err != nil {
		return SQLiteTableDetail{}, err
	}

	query, ok := findManagedTableQuery(queries, name)
	if !ok {
		return SQLiteTableDetail{}, ErrSQLiteTableNotFound
	}

	tableName, expectedColumns, primaryKeys, err := inspectModelSchema(query.sample)
	if err != nil {
		return SQLiteTableDetail{}, err
	}

	reader, err := ncp.Require[sqliteTableReader](p.services, interfaces.DpStorageName)
	if err != nil {
		return SQLiteTableDetail{}, err
	}

	columns, rows, rowCount, err := reader.ReadSQLiteTable(tableName, page, perPage)
	if err != nil {
		if errors.Is(err, dpcorestorage.ErrSQLiteTableNotFound) {
			columns = expectedColumns
			rows = []map[string]any{}
			rowCount = 0
		} else {
			return SQLiteTableDetail{}, err
		}
	}

	if len(columns) == 0 {
		columns = expectedColumns
	}

	return SQLiteTableDetail{
		Name:        tableName,
		Type:        query.typeTag,
		Columns:     columns,
		PrimaryKeys: primaryKeys,
		Rows:        rows,
		RowCount:    rowCount,
		Page:        normalizePage(page),
		PerPage:     normalizePerPage(perPage),
	}, nil
}

func (p *SqliteTableProvider) managedTableQueries() ([]managedTableQuery, error) {
	idcInfoMng, err := ncp.Require[model.IIdcInfoMng](p.services, interfaces.DpIdcInfoStorageName)
	if err != nil {
		return nil, err
	}

	productInfoMng, err := ncp.Require[model.IProductRepository](p.services, interfaces.DPProductInfoName)
	if err != nil {
		return nil, err
	}

	deployInfoMng, err := ncp.Require[model.DeployRepository](p.services, interfaces.DpDeployInfoStorageName)
	if err != nil {
		return nil, err
	}

	certInfoMng, err := ncp.Require[model.ICerInfoMng](p.services, interfaces.DpCertInfoStorageName)
	if err != nil {
		return nil, err
	}

	topoInfoMng, err := ncp.Require[model.ITopoInfoMng](p.services, interfaces.DpTopoInfoStorageName)
	if err != nil {
		return nil, err
	}

	operateLogMng, err := ncp.Require[model.IOperateLogMng](p.services, interfaces.DpOperateLogStorageName)
	if err != nil {
		return nil, err
	}

	serviceGroupMng, err := ncp.Require[model.IServiceGroupMng](p.services, interfaces.DpServiceGroupMngStorageName)
	if err != nil {
		return nil, err
	}

	configRepo, err := ncp.Require[model.ConfigRepository](p.services, interfaces.DpConfigDataStorageName)
	if err != nil {
		return nil, err
	}

	var optRepo model.OptInfoRepository
	if service, ok := p.services.Resolve(interfaces.DpOperateLogStorageName); ok {
		optRepo, _ = service.(model.OptInfoRepository)
	}

	queries := []managedTableQuery{
		{
			sample:  model.IdcInfo{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := idcInfoMng.GetIdcInfo()
				return int64(len(items)), err
			},
		},
		{
			sample:  model.ProductInfo{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := productInfoMng.GetAllProductInfo()
				return int64(len(items)), err
			},
		},
		{
			sample:  model.ProductVersionInfo{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := productInfoMng.GetAllProductVersion()
				return int64(len(items)), err
			},
		},
		{
			sample:  model.ProductPkgInfo{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := productInfoMng.GetAllProductPkgInfo()
				return int64(len(items)), err
			},
		},
		{
			sample:  model.DeployIpInfo{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := deployInfoMng.GetAllDeployIpInfo()
				return int64(len(items)), err
			},
		},
		{
			sample:  model.DeployPort{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := deployInfoMng.GetAllDeployPort()
				return int64(len(items)), err
			},
		},
		{
			sample:  model.DeployMicroPort{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := deployInfoMng.GetAllDeployMicroPort()
				return int64(len(items)), err
			},
		},
		{
			sample:  model.DeployFileInfo{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := deployInfoMng.GetAllDeployFileInfo()
				return int64(len(items)), err
			},
		},
		{
			sample:  model.CertInfo{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := certInfoMng.GetAllCertInfo()
				return int64(len(items)), err
			},
		},
		{
			sample:  model.TopoInfo{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := topoInfoMng.GetAllTopoInfo()
				return int64(len(items)), err
			},
		},
		{
			sample:  model.OperateLog{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				_, total, err := operateLogMng.FindAll(model.NewPageable().SetPage(0).SetSize(1))
				return total, err
			},
		},
		{
			sample:  model.ServiceGroupMng{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := serviceGroupMng.GetAllServiceGroupMng()
				return int64(len(items)), err
			},
		},
		{
			sample:  model.ServiceGroupInfo{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := serviceGroupMng.GetAllServiceGroupInfo()
				return int64(len(items)), err
			},
		},
		{
			sample:  model.ConfigDataInfo{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := configRepo.GetAllConfigDataInfo()
				return int64(len(items)), err
			},
		},
		{
			sample:  model.ConfigRegInfo{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := configRepo.GetAllConfigRegInfo()
				return int64(len(items)), err
			},
		},
	}

	if optRepo != nil {
		queries = append(queries, managedTableQuery{
			sample:  model.SystemParam{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := optRepo.GetAllSystemParam()
				return int64(len(items)), err
			},
		})
	}
	if pkgRepo, err := ncp.Require[model.IPkgFileInfoMng](p.services, interfaces.DpPkgFileInfoStorageName); err == nil {
		queries = append(queries, managedTableQuery{
			sample:  model.PkgFileInfo{},
			typeTag: "managed",
			countFn: func() (int64, error) {
				items, err := pkgRepo.GetAllPkgFileInfo()
				return int64(len(items)), err
			},
		})
	}

	return queries, nil
}

func buildManagedTableSummary(query managedTableQuery) (SQLiteTableSummary, error) {
	tableName, columnCount, primaryKeys, err := inspectModelDefinition(query.sample)
	if err != nil {
		return SQLiteTableSummary{}, err
	}

	rowCount, err := query.countFn()
	if err != nil {
		if isMissingSQLiteTableError(err) {
			rowCount = 0
		} else {
			return SQLiteTableSummary{}, err
		}
	}

	return SQLiteTableSummary{
		Name:         tableName,
		Type:         query.typeTag,
		RowCount:     rowCount,
		ColumnCount:  columnCount,
		PrimaryKeys:  primaryKeys,
		PrimaryCount: len(primaryKeys),
	}, nil
}

func findManagedTableQuery(queries []managedTableQuery, tableName string) (managedTableQuery, bool) {
	for _, query := range queries {
		name, _, _, err := inspectModelSchema(query.sample)
		if err != nil {
			continue
		}
		if name == tableName {
			return query, true
		}
	}

	return managedTableQuery{}, false
}

func inspectModelDefinition(sample any) (string, int, []string, error) {
	tableName, columns, primaryKeys, err := inspectModelSchema(sample)
	if err != nil {
		return "", 0, nil, err
	}

	return tableName, len(columns), primaryKeys, nil
}

func inspectModelSchema(sample any) (string, []string, []string, error) {
	type tableNamer interface {
		TableName(model.Namer) string
	}

	namer, ok := sample.(tableNamer)
	if !ok {
		return "", nil, nil, errors.New("model does not expose TableName")
	}

	fields := collectModelFields(reflect.TypeOf(sample))
	columns := make([]string, 0, len(fields))
	primaryKeys := make([]string, 0)
	for _, field := range fields {
		columns = append(columns, field.name)
		if field.primaryKey {
			primaryKeys = append(primaryKeys, field.name)
		}
	}

	tablePrefix, err := config.GetDatabase().EffectiveTablePrefix()
	if err != nil {
		return "", nil, nil, err
	}
	namingStrategy := schema.NamingStrategy{TablePrefix: tablePrefix, SingularTable: true}
	return namer.TableName(namingStrategy), columns, primaryKeys, nil
}

type modelField struct {
	name       string
	primaryKey bool
}

func collectModelFields(modelType reflect.Type) []modelField {
	for modelType.Kind() == reflect.Pointer {
		modelType = modelType.Elem()
	}

	if modelType.Kind() != reflect.Struct {
		return nil
	}

	fields := make([]modelField, 0, modelType.NumField())
	for i := 0; i < modelType.NumField(); i++ {
		field := modelType.Field(i)

		if field.PkgPath != "" {
			continue
		}

		gormTag := field.Tag.Get("gorm")
		if gormTag == "-" || strings.Contains(gormTag, "-;") || strings.Contains(gormTag, ";-") {
			continue
		}

		if field.Anonymous && shouldExpandEmbeddedField(field) {
			fields = append(fields, collectModelFields(field.Type)...)
			continue
		}

		fieldName := resolveColumnName(field)
		if fieldName == "" {
			continue
		}

		fields = append(fields, modelField{
			name:       fieldName,
			primaryKey: hasPrimaryKeyTag(field),
		})
	}

	return fields
}

func shouldExpandEmbeddedField(field reflect.StructField) bool {
	fieldType := field.Type
	for fieldType.Kind() == reflect.Pointer {
		fieldType = fieldType.Elem()
	}

	return fieldType.Kind() == reflect.Struct
}

func resolveColumnName(field reflect.StructField) string {
	gormTag := field.Tag.Get("gorm")
	for _, part := range strings.Split(gormTag, ";") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "column:") {
			return strings.TrimPrefix(part, "column:")
		}
	}

	jsonTag := field.Tag.Get("json")
	if jsonTag != "" {
		name := strings.Split(jsonTag, ",")[0]
		if name != "" && name != "-" {
			return name
		}
	}

	return strings.ToLower(field.Name)
}

func hasPrimaryKeyTag(field reflect.StructField) bool {
	gormTag := field.Tag.Get("gorm")
	for _, part := range strings.Split(gormTag, ";") {
		if strings.TrimSpace(part) == "primaryKey" {
			return true
		}
	}
	return false
}

func isMissingSQLiteTableError(err error) bool {
	if err == nil {
		return false
	}

	return strings.Contains(strings.ToLower(err.Error()), "no such table:")
}

func normalizePage(page int) int {
	if page <= 0 {
		return 1
	}

	return page
}

func normalizePerPage(perPage int) int {
	if perPage <= 0 {
		return 20
	}

	return perPage
}
