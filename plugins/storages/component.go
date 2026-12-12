package storages

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/andrewbytecoder/nmq/interfaces"
	dpcore "github.com/andrewbytecoder/nmq/interfaces/dpcore"
	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
	ncp "github.com/andrewbytecoder/nmq/interfaces/nmq"
	"github.com/andrewbytecoder/nmq/internal/config"
	repository "github.com/andrewbytecoder/nmq/plugins/storages/repository"
	"github.com/andrewbytecoder/nmq/version"
)

type Component struct {
	ncp.Base
	storage        *repository.Storage
	peersInstalled bool
}

func New() *Component { return &Component{} }

func (c *Component) Name() string           { return interfaces.StorageComponentName }
func (c *Component) Dependencies() []string { return nil }

func (c *Component) Version() string {
	componentInfo, err := version.GetComponentVersion(interfaces.StorageComponentName)
	if err != nil {
		return "v1.0.0.100"
	}
	return componentInfo.Version
}

func (c *Component) Init(ctx ncp.Context) error {
	c.Bind(ctx)
	c.storage = repository.NewDeferredStorage(c.Log)
	if err := repository.AutoMigrate(c.storage); err != nil {
		return err
	}
	if shouldDelayInitialization(*config.GetDatabase()) {
		c.Log.Info("defer rqlite storage initialization until ConfigEnv")
		return nil
	}
	if err := c.storage.Initialize(ctx.GetContext(), storageOptions(ctx.GetWorkDir(), *config.GetDatabase())); err != nil {
		return err
	}
	return c.storage.AutoMigrate()
}

func (c *Component) Start(context.Context) error { return nil }
func (c *Component) Stop(context.Context) error  { return c.storage.Close() }

func (c *Component) Services() map[string]any {
	return map[string]any{
		interfaces.DpStorageName:                c,
		interfaces.DpIdcInfoStorageName:         c.storage.GetIdcInfo(),
		interfaces.DPProductInfoName:            c.storage.GetProductInfo(),
		interfaces.DpDeployInfoStorageName:      c.storage.GetDeployInfo(),
		interfaces.DpCertInfoStorageName:        c.storage.GetCertInfo(),
		interfaces.DpTopoInfoStorageName:        c.storage.GetTopoInfo(),
		interfaces.DpOperateLogStorageName:      c.storage.GetOperateLogInfo(),
		interfaces.DpServiceGroupMngStorageName: c.storage.GetServiceGroupMng(),
		interfaces.DpConfigDataStorageName:      c.storage.GetConfigDataInfo(),
		interfaces.DpRoleInfoStorageName:        c.storage.GetRoleInfo(),
		interfaces.DpUserInfoStorageName:        c.storage.GetUserInfo(),
		interfaces.DpPkgFileInfoStorageName:     c.storage.GetPkgFileInfo(),
		interfaces.DpDeployTaskStateStorageName: c.storage.GetDeployTaskStateHistory(),
	}
}

func (c *Component) Initialize(ctx context.Context, options dpcore.StorageOptions) error {
	return c.storage.Initialize(ctx, options)
}
func (c *Component) Ready() bool        { return c.storage.Ready() }
func (c *Component) AutoMigrate() error { return c.storage.AutoMigrate() }
func (c *Component) LoadNCPCTLInventory() (dpcore.NCPCTLInventory, error) {
	return c.storage.LoadNCPCTLInventory()
}
func (c *Component) DeleteProductData(names []string, cluster bool) ([]model.ProductInfo, error) {
	return c.storage.DeleteProductData(names, cluster)
}
func (c *Component) ReadSQLiteTable(name string, page, size int) ([]string, []map[string]any, int64, error) {
	return c.storage.ReadSQLiteTable(name, page, size)
}

func shouldDelayInitialization(cfg config.DatabaseConfig) bool {
	return strings.EqualFold(cfg.Type, "rqlite") && cfg.EnableInstall && len(cfg.Addresses) == 0
}

func storageOptions(workDir string, cfg config.DatabaseConfig) dpcore.StorageOptions {
	path := cfg.Path
	if path != "" && !filepath.IsAbs(path) {
		path = filepath.Join(workDir, path)
	}
	tablePrefix, _ := cfg.EffectiveTablePrefix()
	return dpcore.StorageOptions{
		Type: cfg.Type, Path: path, Host: cfg.Host, Port: cfg.Port, RaftPort: cfg.RaftPort,
		Addresses: append([]string(nil), cfg.Addresses...), Name: cfg.Name, User: cfg.User,
		Password: cfg.Password, Timeout: cfg.RequestTimeout(), Consistency: cfg.Consistency,
		TablePrefix: tablePrefix,
	}
}
