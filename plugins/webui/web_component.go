package webui

import (
	"context"
	"fmt"

	"github.com/andrewbytecoder/nmq/interfaces"
	dpcore "github.com/andrewbytecoder/nmq/interfaces/dpcore"
	"github.com/andrewbytecoder/nmq/interfaces/dpproxy"
	ncp "github.com/andrewbytecoder/nmq/interfaces/nmq"
	"github.com/andrewbytecoder/nmq/internal/config"
	"github.com/andrewbytecoder/nmq/pkg/utils/cert"
	"github.com/andrewbytecoder/nmq/plugins/webui/api"
	"github.com/andrewbytecoder/nmq/plugins/webui/certificates"
	"github.com/andrewbytecoder/nmq/plugins/webui/ctx"
	"github.com/andrewbytecoder/nmq/plugins/webui/routeinfoprovider"
	"github.com/andrewbytecoder/nmq/plugins/webui/storage"
	"github.com/andrewbytecoder/nmq/version"
	"go.uber.org/zap"
)

type WebUI struct {
	ncp.Base

	ctx    *ctx.Context
	server *api.Server
}

func New() *WebUI { return &WebUI{} }

func (c *WebUI) Name() string { return interfaces.WebComponentName }

func (c *WebUI) Version() string {
	componentInfo, err := version.GetComponentVersion(interfaces.WebComponentName)
	if err != nil {
		return "v1.0.0.100"
	}

	return componentInfo.Version
}

func (c *WebUI) Dependencies() []string {
	return []string{interfaces.DpComponentName, interfaces.DpProxyComponentName}
}

func (c *WebUI) Init(ncpCtx ncp.Context) error {
	c.Bind(ncpCtx)
	c.ctx = ctx.NewContext(ncpCtx)

	return nil
}

func (c *WebUI) Start(runCtx context.Context) error {
	r, err := ncp.Require[dpproxy.IRouter](c.NmqCtx, interfaces.DpProxyRouter)
	if err != nil {
		return err
	}
	c.ctx.SetRouter(r)

	server, err := c.newServer()
	if err != nil {
		return err
	}
	c.server = server

	serverErrors, err := server.Start(config.GetWebHttpAddress())
	if err != nil {
		return fmt.Errorf("listen webui: %w", err)
	}
	go func() {
		select {
		case err := <-serverErrors:
			if err != nil {
				c.Log.Error("serve webui plugin failed", zap.Error(err))
				c.NmqCtx.Exit()
			}
		case <-runCtx.Done():
		}
	}()

	return nil
}

func (c *WebUI) Stop(ctx context.Context) error {
	if c.server == nil {
		return nil
	}
	return c.server.Shutdown(ctx)
}

func (c *WebUI) newServer() (*api.Server, error) {
	listenAddr := config.GetWebHttpAddress()
	certFile, _ := cert.ResolveFilePaths(c.NmqCtx.GetWorkDir(), c.NmqCtx.GetCertPath())
	platformStatus, err := ncp.Require[dpcore.IPlatformInstallStatusProvider](c.NmqCtx, interfaces.DpDeployerName)
	if err != nil {
		return nil, fmt.Errorf("resolve platform install status provider: %w", err)
	}

	server, err := api.NewServer(api.Config{
		Ctx:                    c.ctx,
		Logger:                 c.Log,
		DashboardPath:          "/dashboard",
		APIBasePath:            "/api",
		ListenAddr:             listenAddr,
		StorageProvider:        storage.NewSQLiteTableProvider(c.NmqCtx, c.Log),
		RouteProvider:          routeinfoprovider.New(c.ctx.GetRouter()),
		CertificateProvider:    certificates.NewFileProvider(certFile),
		PlatformStatusProvider: platformStatus,
	})
	if err != nil {
		return nil, fmt.Errorf("create webui server: %w", err)
	}

	c.Log.Info("starting webui plugin",
		zap.String("listenAddr", listenAddr),
		zap.String("dashboardURL", fmt.Sprintf("http://%s/dashboard/", listenAddr)),
	)

	return server, nil
}
