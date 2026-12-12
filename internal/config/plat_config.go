package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const PlatConfigFileName = "config.yaml"

// PlatConfig represents the platform configuration mounted in the NCP work directory.
type PlatConfig struct {
	Global   GlobalConfig             `yaml:"global"`
	Network  NetworkConfig            `yaml:"network"`
	Products map[string]ProductDetail `yaml:"products"`
}

type GlobalConfig struct {
	InstallSubDirName string            `yaml:"installSubDirName"`
	ProductLabel      map[string]string `yaml:"productLabel"`
	DisableGetNode    bool              `yaml:"disableGetNode"`
	EnableVRF         bool              `yaml:"enableVRF"`
	RegistryDomain    string            `yaml:"registryDomain"`
	Storage           StorageConfig     `yaml:"storage"`
	LocalDCName       string            `yaml:"localDCName"`
	DCList            []DCItem          `yaml:"dcList"`
	WorkerNodes       []string          `yaml:"workerNodes"`
	NetworkConfigPath string            `yaml:"networkConfigFilePath"`
	HelmSpecialValues string            `yaml:"helmSpecailValues"`
	Gateway           GatewayConfig     `yaml:"gateway"`
}

type StorageConfig struct {
	// Legacy fields are kept for compatibility with earlier platform config files.
	FileStorageClass      string         `yaml:"fileStorageClass"`
	FileStorageAccessMode string         `yaml:"fileStorageAccessMode"`
	BlockStorageClass     string         `yaml:"blockStorageClass"`
	FileFS                StorageBackend `yaml:"fileFs"`
	Block                 StorageBackend `yaml:"block"`
	S3Object              S3ObjectConfig `yaml:"s3Object"`
}

type StorageBackend struct {
	StorageClass string `yaml:"storageClass"`
	AccessMode   string `yaml:"accessMode"`
}

type S3ObjectConfig struct {
	Enabled      bool   `yaml:"enabled"`
	StorageClass string `yaml:"storageClass"`
	Region       string `yaml:"region"`
	BucketName   string `yaml:"bucketName"`
	AccessKey    string `yaml:"accessKey"`
	SecretKey    string `yaml:"secretKey"`
	Endpoint     string `yaml:"endpoint"`
	SecretName   string `yaml:"secretName"`
}

type DCItem struct {
	Name  string `yaml:"name"`
	Local bool   `yaml:"local"`
}

type GatewayConfig struct {
	Namespace string `yaml:"namespace"`
	ClassName string `yaml:"className"`
	HTTPPort  int    `yaml:"httpPort"`
	HTTPSPort int    `yaml:"httpsPort"`
}

type NetworkConfig struct {
	ExternalNetwork NetworkInterfaceConfig `yaml:"externalNetwork"`
	InternalNetwork NetworkInterfaceConfig `yaml:"internalNetwork"`
	NMSNetwork      NetworkInterfaceConfig `yaml:"nmsNetwork"`
}

type NetworkInterfaceConfig struct {
	VIPAddressPool string               `yaml:"vipAddressPool"`
	Gateway        NetworkGatewayConfig `yaml:"gateway"`
	LoadBalancer   NetworkLBConfig      `yaml:"loadBalancer"`
	Multus         NetworkMultusConfig  `yaml:"multus"`
}

type NetworkGatewayConfig struct {
	Enabled        bool   `yaml:"enabled"`
	EnableDomain   bool   `yaml:"enableDomain"`
	DomainSuffix   string `yaml:"domainSuffix"`
	VIP            string `yaml:"vip"`
	RemoteVIP      string `yaml:"remoteVip"`
	VIPAddressPool string `yaml:"vipAddressPool"`
	VRFRouteID     int    `yaml:"vrfRouteId"`
}

type NetworkLBConfig struct {
	EnableDomain bool   `yaml:"enableDomain"`
	DomainSuffix string `yaml:"domainSuffix"`
}

type NetworkMultusConfig struct {
	EnableDomain bool   `yaml:"enableDomain"`
	DomainSuffix string `yaml:"domainSuffix"`
}

type ProductDetail struct {
	Namespace          string            `yaml:"namespace"`
	VARReplicas2Num    int               `yaml:"VAR_REPLICAS_2_NUM"`
	VARReplicas3Num    int               `yaml:"VAR_REPLICAS_3_NUM"`
	VAREtcdReplicasNum int               `yaml:"VAR_ETCD_REPLICAS_NUM"`
	SeparateDeployDB   int               `yaml:"separateDeployDB"`
	MiddlewareLabel    string            `yaml:"middlewareLabel"`
	NetworkConfigMap   string            `yaml:"networkConfigMap"`
	NodeSelector       map[string]string `yaml:"nodeSelector"`
}

func LoadPlatConfig(workDir string) error {
	return ParsePlatConfig(filepath.Join(workDir, PlatConfigFileName))
}

func ParsePlatConfig(yamlPath string) error {
	data, err := os.ReadFile(yamlPath)
	if err != nil {
		// 平台配置文件在某些环境下根本不存在（如未挂载平台配置的轻量部署）。
		// 此时允许以空配置启动，而非致命退出；仅当文件存在但读/解析失败才报错。
		if os.IsNotExist(err) {
			platConfig = PlatConfig{}
			platConfigPath = yamlPath
			fmt.Fprintf(os.Stderr, "[warn] platform config %q not found, using empty config\n", yamlPath)
			return nil
		}
		return fmt.Errorf("read platform config %q: %w", yamlPath, err)
	}

	var parsed PlatConfig
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("parse platform config %q: %w", yamlPath, err)
	}

	platConfig = parsed
	platConfigPath = yamlPath
	return nil
}

func ReloadPlatConfig() error {
	if platConfigPath == "" {
		return fmt.Errorf("platform config has not been loaded")
	}
	return ParsePlatConfig(platConfigPath)
}

func GetPlatConfig() *PlatConfig {
	return &platConfig
}

func (p *PlatConfig) GetIdcList() []string {
	idcList := make([]string, 0, len(p.Global.DCList))
	for _, dc := range p.Global.DCList {
		idcList = append(idcList, dc.Name)
	}
	return idcList
}

func (p *PlatConfig) GetProductList() []string {
	productList := make([]string, 0, len(p.Products))
	for _, product := range p.Products {
		productList = append(productList, product.Namespace)
	}
	return productList
}

func (p *PlatConfig) GetLocalIdcName() string {
	return p.Global.LocalDCName
}

func (p *PlatConfig) GetWorkerNodes() []string {
	return p.Global.WorkerNodes
}

func (p *PlatConfig) GetProductDetailByType(productType string) ProductDetail {
	if product, ok := p.Products[productType]; ok {
		return product
	}
	return ProductDetail{}
}

func (p *PlatConfig) UsesPVCStorage() bool {
	storage := p.Global.Storage
	return storage.FileStorageClass != "" || storage.BlockStorageClass != "" ||
		storage.FileFS.StorageClass != "" || storage.Block.StorageClass != ""
}
