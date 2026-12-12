package dpcore

import (
	"context"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore/model"
)

type TopologyChangeOperation string

const (
	TopologyChangeAuto   TopologyChangeOperation = ""
	TopologyChangeAdd    TopologyChangeOperation = "add"
	TopologyChangeExpand TopologyChangeOperation = "expand"
	TopologyChangeUpdate TopologyChangeOperation = "update"
	TopologyChangeDelete TopologyChangeOperation = "delete"
)

const (
	ProductOperationInstall   = "INSTALL"
	ProductOperationUpgrade   = "UPGRADE"
	ProductOperationUninstall = "UNINSTALL"
)

type VIPSettings struct {
	VIP           string
	VIPv6         string
	VIPInternal   string
	VIPv6Internal string
	VIP2          string
	VIP2v6        string
}

type IRuntimeSync interface {
	PublishTopologyChange(ctx context.Context, changed []model.TopoInfo, operation TopologyChangeOperation) error
	SyncProductState(ctx context.Context, productID, operation string) error
	NotifyCP(ctx context.Context, productID string) error
	SyncVIPSettings(ctx context.Context, productID string, settings VIPSettings) error
}
