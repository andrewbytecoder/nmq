package dpcore

import (
	"context"
	"errors"
	"time"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
)

const (
	StorageSqlite   = "sqlite"
	StorageMysql    = "mysql"
	StoragePostgres = "postgresql"
	StorageRQLite   = "rqlite"
)

var ErrStorageNotReady = errors.New("storage is not initialized")

type StorageOptions struct {
	Type, Path, Host, Name, User, Password, Consistency, TablePrefix string
	Port, RaftPort                                                   int
	Addresses                                                        []string
	Timeout                                                          time.Duration
}

type StorageBootstrapNode struct {
	Type, InternalIP, InternalIPv6, ExternalIP, ExternalIPv6, User, Password string
	SSHPort                                                                  int
}

type StorageBootstrapRequest struct {
	RuntimeEnv string
	WorkDir    string
	Nodes      []StorageBootstrapNode
}

// NCPCTLInventory is the read-only platform inventory needed by ncpctl. Keeping
// this query behind the storage plugin lets the CLI work with rqlite and legacy
// SQLite without opening either database directly.
type NCPCTLInventory struct {
	Products           []model.ProductInfo    `json:"products"`
	Nodes              []model.DeployIpInfo   `json:"nodes"`
	ProductServices    []NCPCTLProductService `json:"productServices,omitempty"`
	HarborStorageInfos string                 `json:"harborStorageInfos"`
}

type NCPCTLProductService struct {
	ProductID   string `json:"productId"`
	ServiceName string `json:"serviceName"`
}

type IStorageMng interface {
	Initialize(context.Context, StorageOptions) error
	Ready() bool
	// AutoMigrate 自动进行数据库迁移
	AutoMigrate() error
	LoadNCPCTLInventory() (NCPCTLInventory, error)
	// DeleteProductData deletes product-scoped records in one transaction. Product
	// names are Kubernetes namespaces as stored in product_info.product_name.
	DeleteProductData(productNames []string, deleteClusterState bool) ([]model.ProductInfo, error)
}

type IStorageBootstrap interface {
	Bootstrap(context.Context, StorageBootstrapRequest) error
	InstallPeers(context.Context, StorageBootstrapRequest) error
}
