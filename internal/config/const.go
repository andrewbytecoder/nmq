package config

const (
	YsPK8sGroupId       = "0"
	YsPK8sGroupName     = "YsP Group"
	ProductPlatformName = "YsP"
	// ProductMinimalPlatformName is the product type for the platform layer (base-services / YsP).
	ProductMinimalPlatformName = "YsPMini"
)

// 服务类型，用于界面显示具体的服务类型
const (
	ServiceTypeDeployment  string = "Deployment"
	ServiceTypeStatefulSet string = "StatefulSet"
	ServiceTypeDaemonSet   string = "DaemonSet"
	ServiceTypeCronJob     string = "CronJob"
	ServiceTypeJob         string = "Job"
	ServiceTypeOther       string = "Other"
	ServiceTypeService     string = "Service"
	ServiceTypeIngress     string = "Ingress"
	ServiceTypeConfigMap   string = "ConfigMap"
	ServiceTypeSecret      string = "Secret"
	ServiceTypePvc         string = "Pvc"
	ServiceTypePv          string = "Pv"
	ServiceTypeNode        string = "Node"
	ServiceTypePod         string = "Pod"
)

//go:generate stringer -type=YsPVersion -linecomment
type YsPVersion int

const (
	WebVersionMini YsPVersion = iota // Mini
	WebVersion3                      // YsP3.x
	WebVersion4                      // YsP4.x
)
