package dpcore

type IMicroClient interface {
	GetToken() (*ServiceManagerTokenInfo, error)
	RefreshToken() (*ServiceManagerTokenInfo, error)

	GetProductByName(productName string) ([]ProductService, error)
	DeleteProductByName(productName string) error
	GetServiceInfo(productName, serviceName, copyName string) (*SubService, error)
	DeleteService(productName, serviceName, copyName string) error
	AddServiceInfo(serviceInfo MicroServiceInfo) error
	UpdateServiceStatus(productName, serviceName, copyName, status string) error

	GetResourceInfoByProduct(productName string) ([]ProductResourceInfo, error)
	GetResourceInfo(productName, resourceName string) ([]ProductResourceInfo, error)
	AddResourceInfo(body ResourceInfoRequest) error
	UpdateResourceInfo(productName, resourceName string, body ResourceInfoRequest) error
	DeleteResourceInfoByProduct(productName string) error
	DeleteResourceInfo(productName, resourceName string) error

	GetServicePortsByProduct(productName string) ([]ServicePortInfo, error)
	GetServicePort(productName, servicePortName string) ([]ServicePortInfo, error)
	AddServicePort(body ServicePortRequest) error
	UpdateServicePort(productName, servicePortName string, body ServicePortRequest) error
	DeleteServicePortsByProduct(productName string) error
	DeleteServicePort(productName, servicePortName string) error

	GetAllAlarmInfo() ([]AlarmInfo, error)
	GetAlarmInfo(productName, serviceName, copyName string, id int) ([]AlarmInfo, error)
	AddAlarmInfo(body AlarmInfoRequest) error
	CancelAlarm(productName, serviceName, copyName string, id int, body AlarmInfoRequest) error

	RegisterWorkNode(workNodeInfo *WorkNodeInfo) error
	GetAllWorkNodes() ([]WorkNodeInfo, error)
	GetWorkNode(nodeName string) ([]WorkNodeInfo, error)
	UpdateWorkNode(nodeName string, workNodeInfo *WorkNodeInfo) error
	DeleteWorkNode(nodeName string) error

	GetServiceStatusByProduct(productName string) ([]ServiceStatusInfo, error)
	GetServiceStatus(productName, serviceName, copyName string) ([]ServiceStatusInfo, error)
	GetAllProductInfo() ([]ProductInfo, error)
	GetProductInfo(productName string) ([]ProductInfo, error)
	GetCopyStatusByProduct(productName string) ([]CopyStatusInfo, error)
	GetCopyStatus(productName, serviceName, serviceVersion, copyName string) ([]CopyStatusInfo, error)
	GetEventLog(productName string) (string, error)
}

type ServiceManagerTokenInfo struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type EnvItem struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type ResourceLimit struct {
	CPU    string `json:"cpu"`
	Memory string `json:"memory"`
}

type EmptyDir struct {
	Medium    string `json:"medium"`
	SizeLimit string `json:"sizeLimit"`
}

type HostPath struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

type Volume struct {
	Name     string    `json:"name"`
	EmptyDir *EmptyDir `json:"emptyDir,omitempty"`
	HostPath *HostPath `json:"hostPath,omitempty"`
}

type ProbeInfo struct {
	URL  string `json:"url"`
	Port int    `json:"port"`
}

type DeployInfo struct {
	Env     []EnvItem     `json:"env"`
	Limit   ResourceLimit `json:"limit"`
	Volumes []Volume      `json:"volumes"`
}

type SubService struct {
	Name       string     `json:"name"`
	Version    string     `json:"version"`
	CopyName   string     `json:"copy_name"`
	Type       string     `json:"type"`
	CopyCount  string     `json:"copy_count"`
	DeployInfo DeployInfo `json:"deploy_info"`
	ProbeInfo  ProbeInfo  `json:"probe_info"`
	Status     int        `json:"status"`
}

type ProductService struct {
	ProductName    string       `json:"product_name"`
	ProductVersion string       `json:"product_version"`
	Services       []SubService `json:"services"`
}

type MicroServiceInfo struct {
	ProductsInfo []ProductService `json:"servicesinfo"`
}

type ResourceItem struct {
	ResourceName string `json:"resource_name"`
	Content      string `json:"content"`
}

type ProductResourceInfo struct {
	ProductName string         `json:"product_name"`
	Resources   []ResourceItem `json:"resources"`
}

type ResourceInfoRequest struct {
	ResourceInfo []ProductResourceInfo `json:"resourceinfo"`
}

type ServicePortEndpoint struct {
	CopyName string `json:"copy_name"`
	IP       string `json:"ip"`
	Port     int    `json:"port"`
}

type ServicePortInfo struct {
	ProductName     string                `json:"product_name"`
	ServicePortName string                `json:"serviceport_name"`
	HostPort        int                   `json:"hostport"`
	Tag             []string              `json:"tag"`
	DstPort         int                   `json:"dstport,omitempty"`
	TargetPort      int                   `json:"taegetport,omitempty"`
	Endpoints       []ServicePortEndpoint `json:"endpoint,omitempty"`
}

type ServicePortRequest struct {
	ServicesPortInfo []ServicePortInfo `json:"services_port_info"`
}

type AlarmInfo struct {
	AlarmSeq    int    `json:"alarm_seq"`
	AlarmID     int    `json:"alarm_id"`
	ProductName string `json:"product_name,omitempty"`
	ServiceName string `json:"service_name,omitempty"`
	CopyName    string `json:"copy_name,omitempty"`
	NodeName    string `json:"node_name,omitempty"`
	NodeIP      string `json:"node_ip,omitempty"`
	AlarmType   int    `json:"alarm_type"`
	Detail      string `json:"detail"`
}

type AlarmInfoRequest struct {
	AlarmInfo []AlarmInfo `json:"alarm_info"`
}

type Capacity struct {
	CpuFree    string `json:"cpufree"`
	MemoryFree string `json:"memoryfree"`
	DiskFree   string `json:"diskfree"`
	Io         string `json:"io"`
}

type WorkNodeInfo struct {
	Name     string      `json:"name"`
	Tag      interface{} `json:"tag"`
	IP       string      `json:"ip"`
	Version  string      `json:"version"`
	Capacity interface{} `json:"capacity"`
}

type ServiceStatusInfo struct {
	ProductName string `json:"product_name"`
	ServiceName string `json:"service_name"`
	Version     string `json:"version"`
	Status      int    `json:"status"`
}

type ProductInfo struct {
	ProductName    string `json:"product_name"`
	ServiceCnt     int    `json:"service_cnt"`
	RunningCnt     int    `json:"running_cnt"`
	InactiveCnt    int    `json:"inactive_cnt"`
	NotDeployedCnt int    `json:"not_deployed_cnt"`
	Type           string `json:"type"`
	Version        string `json:"version"`
}

type CopyStatusNodeInfo struct {
	Name     string            `json:"name"` // 节点名称
	IP       string            `json:"ip"`   // 节点IP
	Tag      map[string]string `json:"tag"`
	Version  string            `json:"version"`
	Capacity Capacity          `json:"capacity"`
}

type Metrics struct {
	CPU         string `json:"cpu"`
	Memory      string `json:"memory"`
	MemoryLimit string `json:"memory_limit"`
	Reboots     string `json:"reboots"`
	StartTime   string `json:"start_time"`
}

type MetricsInfo struct {
	Metrics Metrics `json:"metrics"`
}

type StatusInfo struct {
	MetricsInfo MetricsInfo `json:"metricsinfo"`
	Createtime  string      `json:"createtime"`
}

type CopyStatusInfo struct {
	ProductName  string             `json:"product_name"`
	ServiceName  string             `json:"service_name"`
	CopyName     string             `json:"copy_name"`
	Status       string             `json:"status"` // Running,
	WorkNodeInfo CopyStatusNodeInfo `json:"worknodeinfo"`
	StatusInfo   StatusInfo         `json:"statusinfo"`
}
