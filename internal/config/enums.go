package config

// UpgradeStatus 定义升级状态枚举
type UpgradeStatus string

const (
	NOOPERATION  UpgradeStatus = "-1" // 不可操作
	ROLLBACKABLE UpgradeStatus = "0"  // 可回退
	UPGRADEABLE  UpgradeStatus = "1"  // 可升级
	UPGRADING    UpgradeStatus = "2"  // 升级中
	ROLLBACKING  UpgradeStatus = "3"  // 回退中
	FAIL         UpgradeStatus = "4"  // 失败
	WAITING      UpgradeStatus = "5"  // 等待中
	SUCCEED      UpgradeStatus = "6"  // 成功
)

// 显示名称映射
var upgradeStatusDisplay = map[UpgradeStatus]string{
	NOOPERATION:  "不可操作",
	ROLLBACKABLE: "可回退",
	UPGRADEABLE:  "可升级",
	UPGRADING:    "升级中",
	ROLLBACKING:  "回退中",
	FAIL:         "失败",
	WAITING:      "等待中",
	SUCCEED:      "成功",
}

// GetDisplayStr 获取 displayStr
func (u UpgradeStatus) GetDisplayStr() string {
	return upgradeStatusDisplay[u]
}

func (u UpgradeStatus) GetCode() string {
	return string(u)
}

// GetNameByCode 根据 code 获取对应的枚举名称
func GetNameByCode(code string) string {
	for status := range upgradeStatusDisplay {
		if string(status) == code {
			return string(status)
		}
	}
	return ""
}

func (u UpgradeStatus) Equal(code string) bool {
	return string(u) == code
}

// TopoNodeType 定义拓扑节点类型枚举
//
//go:generate stringer -type=TopoNodeType -linecomment
type TopoNodeType int

const (
	Master         TopoNodeType = iota // MASTER
	Node                               // NODE
	MasterExtended                     // MASTER-EXTENDED
	NodeExtended                       // NODE-EXTENDED
	Pod                                // POD
	Base                               // BASE
	Core                               // CORE
)

//go:generate stringer -type=DeploymentMode -linecomment
type DeploymentMode int

const (
	Micro   DeploymentMode = iota // MICRO
	Single                        // SINGLE
	Cluster                       // CLUSTER
)

//go:generate stringer -type=ServiceType -linecomment
type ServiceType int

const (
	ServiceTypeK8S          ServiceType = iota // k8s
	ServiceTypeEtcd                            // etcd
	ServiceTypeRedis                           // redis
	ServiceTypeLlf                             // llf
	ServiceTypeWp                              // wp
	ServiceTypeDp                              // dp
	ServiceTypeSwitchCenter                    // switch-center
)

//go:generate stringer -type=ServicePortName -linecomment
type ServicePortName int

const (
	ServicePortWpHttp ServicePortName = iota // WP_HTTP_SERVICE_PORT
)

//go:generate stringer -type=ExecType -linecomment
type ExecType int

const (
	ExecTypeDocker     ExecType = iota // docker
	ExecTypeContainerd                 // containerd
	ExecTypeBin                        // bin
)

//go:generate stringer -type=GoFdFileType -linecomment
type GoFdFileType int

const (
	GoFdFileTypeZip GoFdFileType = iota // zip
	GoFdFileTypeTar                     // tar
)
