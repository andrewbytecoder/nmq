package dpcore

import "context"

type ServiceExpansion struct {
	FromPodID    int
	ToNodeID     int
	ExpansionNum int
	SystemID     string
}

type ReplaceImageOptions struct {
	ProductID   string
	ServiceName string
	PodID       *int
	PackagePath string
}

type IServiceOperator interface {
	RedeployPod(ctx context.Context, podID int) error
	DeployAddedService(ctx context.Context, serviceName, productID, nodeIP string) (int, error)
	ExpandProductServices(ctx context.Context, expansions []ServiceExpansion) ([]int, error)
	DeleteProductService(ctx context.Context, podID int) error
	ReplaceProductImage(ctx context.Context, options ReplaceImageOptions) error
	ReplaceProductCertificates(ctx context.Context, productID string, files []string) error
}
