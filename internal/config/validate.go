package config

func IsOutGap(k8sGroupId string) bool {
	// 假设实现逻辑
	return k8sGroupId != "" && k8sGroupId != YsPK8sGroupId
}
