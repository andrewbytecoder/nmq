package interfaces

const (
	// --------------------------------------------- network -----------------------------------

	// NmqComponentName component name
	NmqComponentName = "nmq"
	// NmqLogger component logger @cap ref NmqComponentName
	NmqLogger = "nmq-logger"
	// NmqComponentManager component manager @cap ref NmqComponentName
	NmqComponentManager = "nmq-component-manager"
	// NmqMetricsRegistry metrics registry
	NmqMetricsRegistry = "nmq-metrics-registry"

	// NetworkComponentName is the name of the network component
	NetworkComponentName = "network"
	// NetworkHttpClient @cap ref NetworkComponentName
	NetworkHttpClient    = "network-http-client"
	StorageComponentName = "storages"

	// DpProxyComponentName is the name of the dpproxy component
	DpProxyComponentName = "dpproxy"

	// DpProxyRouter is the name of the dpproxy router @ref DpProxyComponentName
	DpProxyRouter = "dpproxy-router"

	// DpComponentName is the name of the dp component
	DpComponentName = "dpcore"
	// DpDeployerName @ref DpComponentName
	DpDeployerName = "dp-deployer"
	// DpStorageName @ref StorageComponentName
	DpStorageName = "dp-storage"
	// DpIdcInfoStorageName @ref DpStorageName
	DpIdcInfoStorageName = "dp-idcinfo-storage"
	// DPProductInfoName @ref DpStorageName
	DPProductInfoName = "dp-productinfo-storage"
	// DpDeployInfoStorageName @ref DpStorageName
	DpDeployInfoStorageName = "dp-deployipinfo-storage"
	// DpCertInfoStorageName @ref DpStorageName
	DpCertInfoStorageName = "dp-certinfo-storage"
	// DpTopoInfoStorageName @ref DpStorageName
	DpTopoInfoStorageName = "dp-topoinfo-manager"
	// DpOperateLogStorageName @ref DpStorageName
	DpOperateLogStorageName = "dp-operate-log-storage"
	// DpServiceGroupMngStorageName @ref DpStorageName
	DpServiceGroupMngStorageName = "dp-servicegroupmng-storage"
	// DpConfigDataStorageName @ref DpStorageName
	DpConfigDataStorageName = "dp-configdata-storage"
	// DpRoleInfoStorageName @ref DpStorageName
	DpRoleInfoStorageName = "dp-roleinfo-storage"
	// DpUserInfoStorageName @ref DpStorageName
	DpUserInfoStorageName = "dp-userinfo-storage"
	DpKubeClientName      = "dp-kubeclient"

	// DpHelmClientName @ref DpComponentName
	DpHelmClientName             = "dp-helmclient"
	DpMicroClientName            = "dp-microclient"
	DpRuntimeSyncName            = "dp-runtime-sync"
	DpCronJobName                = "dp-cronjob"
	DpPkgFileInfoStorageName     = "dp-pkgfileinfo-storage"
	DpDeployTaskStateStorageName = "dp-deploy-task-state-storage"

	// ProxyComponentName is the name of the NMQ proxy component
	ProxyComponentName = "proxy"
	// MqComponentName is the name of the message-queue component
	MqComponentName = "mq"

	// WebComponentName is the name of the dp component
	WebComponentName = "webui"
)
