package storage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/andrewbytecoder/nmq/pkg/cache/localcache"
	"go.uber.org/zap"

	dpcoreapi "github.com/andrewbytecoder/nmq/interfaces/dpcore"
	"github.com/andrewbytecoder/nmq/pkg/options"
	"github.com/andrewbytecoder/nmq/plugins/storages/rqlitedriver"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var (
	ErrSQLiteTableNotFound = errors.New("sqlite table not found")

	sqliteTableNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	tablePrefixPattern     = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

const defaultTablePrefix = "ncp_"

// config 存储初始化Storage时的配置参数
type config struct {
	storageType string // 数据库类型 0: sqlite 1: pgsql
	dbPath      string // 数据库存储路径
	log         *zap.Logger
	tablePrefix string
}

// Storage 存储服务的主要结构体，提供对不同数据表的访问
type Storage struct {
	db          *DBProvider
	tablePrefix string
	ready       bool
	log         *zap.Logger               // 日志记录器
	migrates    []func(db *gorm.DB) error // 数据库迁移函数列表
	mux         sync.Mutex                // 互斥锁，用于并发安全

	// 缓存层
	lcache *localcache.Cache

	// 各种数据存储实例的懒加载指针
	idcInfoStorage         *IdcInfoStorage         // IDC信息存储
	productInfoStorage     *ProductInfoStorage     // 产品信息存储
	deployInfoStorage      *DeployInfoStorage      // 部署信息存储
	certInfoStorage        *CertInfoStorage        // 证书信息存储
	topoInfoStorage        *TopoInfoStorage        // 拓扑信息存储
	optLogInfoStorage      *OperateStorage         // 操作日志存储
	serviceGroupMngStorage *ServiceGroupMngStorage // 服务组管理存储
	configDataStorage      *ConfigDataStorage      // 配置数据存储
	roleInfoStorage        *RoleStorage            // 角色与资源关系存储
	userInfoStorage        *UserStorage            // 用户信息存储
	pkgFileInfoStorage     *PkgFileStorage         // 安装包文件信息存储
	deployTaskStateStorage *DeployTaskStateStorage // 部署任务最终状态存储
}

func NewDeferredStorage(log *zap.Logger) *Storage {
	if log == nil {
		log = zap.NewNop()
	}
	unavailable := rqlitedriver.NewUnavailableDB()
	db, err := gorm.Open(sqlite.Dialector{Conn: unavailable}, gormConfig(defaultTablePrefix, false))
	if err != nil {
		panic(fmt.Sprintf("create deferred storage: %v", err))
	}
	storage := &Storage{log: log, db: newDBProvider(db), tablePrefix: defaultTablePrefix}
	storage.ensureRepositories()
	return storage
}

// SetStorageType 设置数据库类型
// 参数 storageType: 数据库类型字符串
// 返回值: Option函数，用于配置Storage
func SetStorageType(storageType string) options.Option {
	return func(c interface{}) {
		c.(*config).storageType = storageType
	}
}

// SetDbPath 设置数据库存储路径, 如果使用sqlite需要填写sqlite存储的路径
// 参数 dbPath: 数据库存储路径
// 返回值: Option函数，用于配置Storage
func SetDbPath(dbPath string) options.Option {
	return func(c interface{}) {
		c.(*config).dbPath = dbPath
	}
}

// SetLogger 设置日志记录器
// 参数 log: zap日志记录器实例
// 返回值: Option函数，用于配置Storage
func SetLogger(log *zap.Logger) options.Option {
	return func(c interface{}) {
		c.(*config).log = log
	}
}

// SetTablePrefix configures the complete physical prefix, including separator.
func SetTablePrefix(tablePrefix string) options.Option {
	return func(c interface{}) {
		c.(*config).tablePrefix = tablePrefix
	}
}

// buildSQLiteDSN 构造 SQLite DSN，开启 WAL 模式并增大 busy_timeout，
// 使读写可并发、写写互斥等待，避免高并发下出现 SQLITE_BUSY。
// 内存库不支持 WAL，保持原样。
func buildSQLiteDSN(dbPath string) string {
	if dbPath == "" || dbPath == ":memory:" || strings.HasPrefix(dbPath, "file::memory:") {
		return dbPath
	}
	separator := "?"
	if strings.Contains(dbPath, "?") {
		separator = "&"
	}
	return dbPath + separator + "_pragma=journal_mode(WAL)&_pragma=busy_timeout(10000)&_pragma=synchronous(NORMAL)"
}

// NewStorage 创建新的Storage实例
// 参数 opts: 可变参数，用于配置Storage的各种选项
// 返回值: Storage实例和可能的错误
func NewStorage(opts ...options.Option) (*Storage, error) {
	// 默认采用sqlite 数据库，并将数据存储在当前目录下的db.db文件中
	c := &config{
		storageType: "sqlite",
		dbPath:      "",
		log:         zap.NewNop(),
		tablePrefix: defaultTablePrefix,
	}
	// 遍历选项
	for _, opt := range opts {
		opt(c)
	}

	// todo: 使用pdsql 进行数据存储
	//if c.storageType == "pgsql" {
	//	// todo: 使用pgsql 进行数据存储
	//}

	storage := NewDeferredStorage(c.log)
	if err := storage.Initialize(context.Background(), dpcoreapi.StorageOptions{
		Type: c.storageType, Path: c.dbPath, TablePrefix: c.tablePrefix,
	}); err != nil {
		return nil, err
	}
	return storage, nil
}

func (s *Storage) Initialize(ctx context.Context, opts dpcoreapi.StorageOptions) error {
	s.mux.Lock()
	defer s.mux.Unlock()
	if s.ready {
		return nil
	}
	tablePrefix, err := normalizeTablePrefix(opts.TablePrefix)
	if err != nil {
		return err
	}
	var db *gorm.DB
	switch strings.ToLower(strings.TrimSpace(opts.Type)) {
	case "", dpcoreapi.StorageSqlite:
		db, err = openSQLite(opts.Path, tablePrefix)
	case dpcoreapi.StorageMysql:
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", opts.User, opts.Password, opts.Host, opts.Port, opts.Name)
		db, err = gorm.Open(mysql.Open(dsn), gormConfig(tablePrefix, false))
	case dpcoreapi.StoragePostgres, "pgsql", "highgo":
		dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable", opts.Host, opts.Port, opts.User, opts.Password, opts.Name)
		db, err = gorm.Open(postgres.Open(dsn), gormConfig(tablePrefix, false))
	case dpcoreapi.StorageRQLite:
		db, err = openRQLite(ctx, opts, tablePrefix)
	default:
		return fmt.Errorf("unsupported storage type %q", opts.Type)
	}
	if err != nil {
		return err
	}
	s.db.Set(db)
	s.tablePrefix = tablePrefix
	s.ready = true
	return nil
}

func openSQLite(dbPath, tablePrefix string) (*gorm.DB, error) {
	// 打开前确保数据库所在目录存在（dbPath 可能是相对路径，如 ./dpproxy/data/dp.db）。
	// 内存库或不带目录的路径跳过。
	if dbPath != "" && dbPath != ":memory:" {
		if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("failed to create sqlite db directory %q: %w", dir, err)
			}
		}
	}

	db, err := gorm.Open(sqlite.Open(buildSQLiteDSN(dbPath)), gormConfig(tablePrefix, false))
	if err != nil {
		return nil, fmt.Errorf("failed to connect sqlite: %w, db path %s", err, dbPath)
	}

	// WAL 模式已允许读写并发，仅用适度的连接池上限避免连接无限增长
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql db: %w", err)
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(10)

	return db, nil
}

func openRQLite(ctx context.Context, opts dpcoreapi.StorageOptions, tablePrefix string) (*gorm.DB, error) {
	addresses := append([]string(nil), opts.Addresses...)
	if len(addresses) == 0 && strings.TrimSpace(opts.Host) != "" && opts.Port > 0 {
		addresses = []string{fmt.Sprintf("http://%s:%d", strings.Trim(opts.Host, "[]"), opts.Port)}
	}
	sqlDB, err := rqlitedriver.Open(addresses, opts.Timeout, opts.User, opts.Password, opts.Consistency)
	if err != nil {
		return nil, fmt.Errorf("create rqlite client: %w", err)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("connect rqlite: %w", err)
	}
	db, err := gorm.Open(sqlite.Dialector{Conn: sqlDB}, gormConfig(tablePrefix, true))
	if err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("initialize rqlite SQLite dialect: %w", err)
	}
	return db, nil
}

func normalizeTablePrefix(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = defaultTablePrefix
	}
	if !tablePrefixPattern.MatchString(value) {
		return "", fmt.Errorf("database table prefix %q is not a valid SQL identifier prefix", value)
	}
	return value, nil
}

func gormConfig(tablePrefix string, skipDefaultTransaction bool) *gorm.Config {
	return &gorm.Config{
		SkipDefaultTransaction: skipDefaultTransaction,
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   tablePrefix,
			SingularTable: true,
		},
	}
}

func (s *Storage) Ready() bool {
	s.mux.Lock()
	defer s.mux.Unlock()
	return s.ready
}

func (s *Storage) ensureRepositories() {
	if s.idcInfoStorage == nil {
		s.idcInfoStorage = &IdcInfoStorage{db: s.db, log: s.log}
	}
	if s.productInfoStorage == nil {
		s.productInfoStorage = &ProductInfoStorage{db: s.db, log: s.log}
	}
	if s.deployInfoStorage == nil {
		s.deployInfoStorage = &DeployInfoStorage{db: s.db, log: s.log}
	}
	if s.certInfoStorage == nil {
		s.certInfoStorage = &CertInfoStorage{db: s.db, log: s.log}
	}
	if s.topoInfoStorage == nil {
		s.topoInfoStorage = &TopoInfoStorage{db: s.db, log: s.log}
	}
	if s.optLogInfoStorage == nil {
		s.optLogInfoStorage = &OperateStorage{db: s.db, log: s.log}
	}
	if s.serviceGroupMngStorage == nil {
		s.serviceGroupMngStorage = &ServiceGroupMngStorage{db: s.db, log: s.log}
	}
	if s.configDataStorage == nil {
		s.configDataStorage = &ConfigDataStorage{db: s.db, log: s.log}
	}
	if s.roleInfoStorage == nil {
		s.roleInfoStorage = &RoleStorage{db: s.db}
	}
	if s.userInfoStorage == nil {
		s.userInfoStorage = &UserStorage{db: s.db}
	}
	if s.pkgFileInfoStorage == nil {
		s.pkgFileInfoStorage = &PkgFileStorage{db: s.db}
	}
	if s.deployTaskStateStorage == nil {
		s.deployTaskStateStorage = &DeployTaskStateStorage{db: s.db, log: s.log}
	}
}

// AutoMigrate 执行所有注册的数据库迁移函数
// 返回值: 执行过程中的错误
func (s *Storage) AutoMigrate() error {
	if !s.Ready() {
		return dpcoreapi.ErrStorageNotReady
	}
	for _, migrateFunc := range s.migrates {
		if err := migrateFunc(s.db.Current()); err != nil {
			return err
		}
	}
	return nil
}

func (s *Storage) LoadNCPCTLInventory() (dpcoreapi.NCPCTLInventory, error) {
	if !s.Ready() {
		return dpcoreapi.NCPCTLInventory{}, dpcoreapi.ErrStorageNotReady
	}
	products, err := s.productInfoStorage.GetAllProductInfo()
	if err != nil {
		return dpcoreapi.NCPCTLInventory{}, fmt.Errorf("query product inventory: %w", err)
	}
	nodes, err := s.deployInfoStorage.GetAllDeployIpInfo()
	if err != nil {
		return dpcoreapi.NCPCTLInventory{}, fmt.Errorf("query node inventory: %w", err)
	}
	topologies, err := s.topoInfoStorage.GetAllTopoInfo()
	if err != nil {
		return dpcoreapi.NCPCTLInventory{}, fmt.Errorf("query topology inventory: %w", err)
	}
	parameters, err := s.optLogInfoStorage.GetAllSystemParam()
	if err != nil {
		return dpcoreapi.NCPCTLInventory{}, fmt.Errorf("query system parameters: %w", err)
	}
	result := dpcoreapi.NCPCTLInventory{Products: products, Nodes: nodes}
	seenServices := make(map[string]struct{})
	for _, topology := range topologies {
		productID := strings.TrimSpace(topology.ProductID)
		serviceName := strings.TrimSpace(topology.ServiceName)
		if productID == "" || serviceName == "" {
			continue
		}
		key := productID + "\x00" + serviceName
		if _, exists := seenServices[key]; exists {
			continue
		}
		seenServices[key] = struct{}{}
		result.ProductServices = append(result.ProductServices, dpcoreapi.NCPCTLProductService{ProductID: productID, ServiceName: serviceName})
	}
	sort.Slice(result.ProductServices, func(i, j int) bool {
		if result.ProductServices[i].ProductID != result.ProductServices[j].ProductID {
			return result.ProductServices[i].ProductID < result.ProductServices[j].ProductID
		}
		return result.ProductServices[i].ServiceName < result.ProductServices[j].ServiceName
	})
	for _, parameter := range parameters {
		if parameter.Code == "HARBOR_STORAGE_INFOS" {
			result.HarborStorageInfos = parameter.Value
			break
		}
	}
	return result, nil
}

func (s *Storage) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	database, err := s.db.DB()
	if err != nil {
		return err
	}
	return database.Close()
}

func (s *Storage) ReadSQLiteTable(tableName string, page int, perPage int) ([]string, []map[string]any, int64, error) {
	if !sqliteTableNamePattern.MatchString(tableName) {
		return nil, nil, 0, fmt.Errorf("invalid sqlite table name: %s", tableName)
	}

	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}

	if !s.db.Migrator().HasTable(tableName) {
		return nil, nil, 0, ErrSQLiteTableNotFound
	}

	columns, err := s.describeSQLiteTable(tableName)
	if err != nil {
		return nil, nil, 0, err
	}

	var total int64
	if err := s.db.Table(tableName).Count(&total).Error; err != nil {
		return nil, nil, 0, err
	}

	rows := make([]map[string]any, 0)
	if total == 0 {
		return columns, rows, total, nil
	}

	offset := (page - 1) * perPage
	if err := s.db.Table(tableName).Limit(perPage).Offset(offset).Find(&rows).Error; err != nil {
		return nil, nil, 0, err
	}

	return columns, normalizeSQLiteRows(rows), total, nil
}

// PersistRQLiteMetadata records the installed cluster endpoints inside rqlite
// so operators can inspect the cluster configuration with the native console.
func (s *Storage) PersistRQLiteMetadata(addresses []string) error {
	type rqliteNodeMetadata struct {
		Address   string `gorm:"primaryKey"`
		IsPrimary bool
		UpdatedAt time.Time
	}

	tableName := s.tablePrefix + "rqlite_nodes"
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(tableName).AutoMigrate(&rqliteNodeMetadata{}); err != nil {
			return err
		}
		if err := tx.Table(tableName).Where("1 = 1").Delete(&rqliteNodeMetadata{}).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		for index, address := range addresses {
			if err := tx.Table(tableName).Create(&rqliteNodeMetadata{
				Address: strings.TrimRight(address, "/"), IsPrimary: index == 0, UpdatedAt: now,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Storage) describeSQLiteTable(tableName string) ([]string, error) {
	type sqliteColumn struct {
		Name string `gorm:"column:name"`
	}

	columns := make([]sqliteColumn, 0)
	query := fmt.Sprintf("PRAGMA table_info(\"%s\")", tableName)
	if err := s.db.Raw(query).Scan(&columns).Error; err != nil {
		return nil, err
	}

	names := make([]string, 0, len(columns))
	for _, column := range columns {
		names = append(names, column.Name)
	}

	return names, nil
}

func normalizeSQLiteRows(rows []map[string]any) []map[string]any {
	normalized := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		item := make(map[string]any, len(row))
		for key, value := range row {
			item[key] = normalizeSQLiteValue(value)
		}
		normalized = append(normalized, item)
	}

	return normalized
}

func normalizeSQLiteValue(value any) any {
	switch typed := value.(type) {
	case []byte:
		return string(typed)
	default:
		return value
	}
}

// RegisterMigrateFunc 注册迁移函数
// 只有使用者才能知道什么时候进行数据的有效迁移
// 参数 migrateFunc: 数据库迁移函数
func (s *Storage) RegisterMigrateFunc(migrateFunc func(db *gorm.DB) error) {
	s.migrates = append(s.migrates, migrateFunc)
}

// GetIdcInfo 获取IDC信息存储实例（懒加载模式）
// 返回值: IdcInfoStorage实例
func (s *Storage) GetIdcInfo() *IdcInfoStorage {
	return s.idcInfoStorage
}

// GetProductInfo 获取产品信息存储实例（懒加载模式）
// 返回值: ProductInfoStorage实例
func (s *Storage) GetProductInfo() *ProductInfoStorage {
	return s.productInfoStorage
}

// GetDeployInfo 获取部署信息存储实例（懒加载模式）
// 返回值: DeployInfoStorage实例
func (s *Storage) GetDeployInfo() *DeployInfoStorage {
	return s.deployInfoStorage
}

// GetCertInfo 获取证书信息存储实例（懒加载模式）
// 返回值: CertInfoStorage实例
func (s *Storage) GetCertInfo() *CertInfoStorage {
	return s.certInfoStorage
}

// GetTopoInfo 获取拓扑信息存储实例（懒加载模式）
// 返回值: TopoInfoStorage实例
func (s *Storage) GetTopoInfo() *TopoInfoStorage {
	return s.topoInfoStorage
}

// GetOperateLogInfo 获取操作日志存储实例（懒加载模式）
// 返回值: OperateLogStorage实例
func (s *Storage) GetOperateLogInfo() *OperateStorage {
	return s.optLogInfoStorage
}

// GetServiceGroupMng 获取服务组管理存储实例（懒加载模式）
// 返回值: ServiceGroupMngStorage实例
func (s *Storage) GetServiceGroupMng() *ServiceGroupMngStorage {
	return s.serviceGroupMngStorage
}

// GetConfigDataInfo 获取配置数据存储实例（懒加载模式）
// 返回值: ConfigDataStorage实例
func (s *Storage) GetConfigDataInfo() *ConfigDataStorage {
	return s.configDataStorage
}

func (s *Storage) GetRoleInfo() *RoleStorage {
	return s.roleInfoStorage
}

func (s *Storage) GetUserInfo() *UserStorage {
	return s.userInfoStorage
}

func (s *Storage) GetPkgFileInfo() *PkgFileStorage {
	return s.pkgFileInfoStorage
}

func (s *Storage) GetDeployTaskStateHistory() *DeployTaskStateStorage {
	return s.deployTaskStateStorage
}
