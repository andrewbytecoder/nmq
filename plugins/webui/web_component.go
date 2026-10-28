package webui

import (
	"context"
	"fmt"

	"github.com/andrewbytecoder/nmq/interfaces"
	"github.com/andrewbytecoder/nmq/interfaces/nmq"
	"github.com/andrewbytecoder/nmq/internal/config"
	"github.com/andrewbytecoder/nmq/plugins/webui/api"
	"github.com/andrewbytecoder/nmq/plugins/webui/ctx"
	"github.com/andrewbytecoder/nmq/plugins/webui/routeinfoprovider"
	"github.com/andrewbytecoder/nmq/plugins/webui/storage"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

const componentName = "webui"

type WebUI struct {
	nmq.Base
	log *zap.Logger
	ctx *ctx.Context
}

func New() *WebUI {
	return &WebUI{}
}

func (c *WebUI) Name() string { return interfaces.ProxyComponentName }

func (c *WebUI) Version() string { return "1.0.0" }

func (c *WebUI) Dependencies() []string { return nil }

func (c *WebUI) Init(context nmq.Context) error {
	c.Bind(context)
	// 1. 初始化上下文环境
	c.ctx = ctx.NewContext(c.NmqCtx)
	return nil
}

func (c *WebUI) Services() map[string]any {
	return map[string]any{}
}

func (c *WebUI) Start(context.Context) error {
	// 2. 初始化路由管理器
	r, err := nmq.Require[gin.IRouter](c.NmqCtx, interfaces.NetworkComponentName)
	if err != nil {
		c.Log.Error("get router manager failed")
		return fmt.Errorf("get router manager failed")
	}
	c.ctx.SetRouter(r)

	return nil
}

func (c *WebUI) Stop(context.Context) error { return nil }

func (c *WebUI) Commands() []*cobra.Command {
	return []*cobra.Command{{
		Use:        "proxy",
		Short:      "Proxy commands",
		Long:       "Proxy commands",
		SuggestFor: []string{"proxy --config.file=proxy.yaml"},
		RunE:       c.Run,
	}}
}

func (c *WebUI) Run(cmd *cobra.Command, args []string) error {
	listenAddr := config.GetNetworkConfig().GetWebuiConfig().GetAddress()

	server, err := api.NewServer(api.Config{
		Ctx:             c.ctx,
		Logger:          c.Log,
		DashboardPath:   "/dashboard",
		APIBasePath:     "/api",
		ListenAddr:      listenAddr,
		StorageProvider: storage.NewSQLiteTableProvider(c.NmqCtx, c.Log),
		RouteProvider:   routeinfoprovider.New(c.ctx.GetRouter()),
	})
	if err != nil {
		c.Log.Error("create webui server failed", zap.Error(err))
		return err
	}

	c.Log.Info("starting webui plugin",
		zap.String("listenAddr", listenAddr),
		zap.String("dashboardURL", fmt.Sprintf("http://%s/dashboard/", listenAddr)),
	)

	return server.Run(listenAddr)
}
