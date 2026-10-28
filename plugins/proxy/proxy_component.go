package proxy

import (
	"context"

	"github.com/andrewbytecoder/nmq/interfaces"
	"github.com/andrewbytecoder/nmq/interfaces/nmq"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

type Component struct {
	nmq.Base
	log *zap.Logger
}

func New() *Component {
	return &Component{}
}

func (c *Component) Name() string { return interfaces.ProxyComponentName }

func (c *Component) Version() string { return "1.0.0" }

func (c *Component) Dependencies() []string { return nil }

func (c *Component) Init(ctx nmq.Context) error {
	c.Bind(ctx)
	return nil
}

func (c *Component) Services() map[string]any {
	return map[string]any{}
}

func (c *Component) Start(context.Context) error { return nil }

func (c *Component) Stop(context.Context) error { return nil }

func (c *Component) Commands() []*cobra.Command {
	return []*cobra.Command{{
		Use:        "proxy",
		Short:      "Proxy commands",
		Long:       "Proxy commands",
		SuggestFor: []string{"proxy --config.file=proxy.yaml"},
		RunE:       c.Run,
	}}
}

func (c *Component) Run(cmd *cobra.Command, args []string) error {

	return nil
}
