package configid

import "fmt"

const (
	MaxIDCLimit      uint32 = 8
	MaxProductLimit  uint32 = 16
	MaxNodeLimit     uint32 = 8
	MaxServiceLimit  uint32 = 256
	MaxInstanceLimit uint32 = 48
)

type Layout struct {
	MaxIDCs            uint32
	MaxProductsPerIDC  uint32
	MaxNodesPerProduct uint32
	MaxServicesPerNode uint32
	MaxInstancesPerSvc uint32
}

type IDKind string

const (
	IDKindInvalid  IDKind = "Invalid"
	IDKindIDC      IDKind = "IDC"
	IDKindProduct  IDKind = "Product"
	IDKindNode     IDKind = "Node"
	IDKindService  IDKind = "Service"
	IDKindInstance IDKind = "Instance"
)

func DefaultLayout() Layout {
	return Layout{
		MaxIDCs:            MaxIDCLimit,
		MaxProductsPerIDC:  MaxProductLimit,
		MaxNodesPerProduct: MaxNodeLimit,
		MaxServicesPerNode: MaxServiceLimit,
		MaxInstancesPerSvc: MaxInstanceLimit,
	}
}

func (l Layout) Validate() error {
	if l.MaxIDCs == 0 || l.MaxIDCs > MaxIDCLimit {
		return fmt.Errorf("MaxIDCs out of range: %d", l.MaxIDCs)
	}
	if l.MaxProductsPerIDC == 0 || l.MaxProductsPerIDC > MaxProductLimit {
		return fmt.Errorf("MaxProductsPerIDC out of range: %d", l.MaxProductsPerIDC)
	}
	if l.MaxNodesPerProduct == 0 || l.MaxNodesPerProduct > MaxNodeLimit {
		return fmt.Errorf("MaxNodesPerProduct out of range: %d", l.MaxNodesPerProduct)
	}
	if l.MaxServicesPerNode == 0 || l.MaxServicesPerNode > MaxServiceLimit {
		return fmt.Errorf("MaxServicesPerNode out of range: %d", l.MaxServicesPerNode)
	}
	if l.MaxInstancesPerSvc == 0 || l.MaxInstancesPerSvc > MaxInstanceLimit {
		return fmt.Errorf("MaxInstancesPerSvc out of range: %d", l.MaxInstancesPerSvc)
	}
	return nil
}

func (l Layout) ServiceSpan() uint32 {
	return 1 + l.MaxInstancesPerSvc
}

func (l Layout) NodeSpan() uint32 {
	return 1 + l.MaxServicesPerNode*l.ServiceSpan()
}

func (l Layout) ProductSpan() uint32 {
	return 1 + l.MaxNodesPerProduct*l.NodeSpan()
}

func (l Layout) IDCSpan() uint32 {
	return 1 + l.MaxProductsPerIDC*l.ProductSpan()
}

func IDCIDWithLayout(layout Layout, idcIndex uint32) (uint32, error) {
	if err := layout.Validate(); err != nil {
		return 0, err
	}
	if idcIndex >= layout.MaxIDCs {
		return 0, fmt.Errorf("idcIndex out of range: %d", idcIndex)
	}
	return idcIndex * layout.IDCSpan(), nil
}

func ProductIDWithLayout(layout Layout, idcIndex, productIndex uint32) (uint32, error) {
	idcID, err := IDCIDWithLayout(layout, idcIndex)
	if err != nil {
		return 0, err
	}
	if productIndex >= layout.MaxProductsPerIDC {
		return 0, fmt.Errorf("productIndex out of range: %d", productIndex)
	}
	return idcID + 1 + productIndex*layout.ProductSpan(), nil
}

func NodeIDWithLayout(layout Layout, idcIndex, productIndex, nodeIndex uint32) (uint32, error) {
	productID, err := ProductIDWithLayout(layout, idcIndex, productIndex)
	if err != nil {
		return 0, err
	}
	if nodeIndex >= layout.MaxNodesPerProduct {
		return 0, fmt.Errorf("nodeIndex out of range: %d", nodeIndex)
	}
	return productID + 1 + nodeIndex*layout.NodeSpan(), nil
}

func ServiceIDWithLayout(layout Layout, idcIndex, productIndex, nodeIndex, serviceIndex uint32) (uint32, error) {
	nodeID, err := NodeIDWithLayout(layout, idcIndex, productIndex, nodeIndex)
	if err != nil {
		return 0, err
	}
	if serviceIndex >= layout.MaxServicesPerNode {
		return 0, fmt.Errorf("serviceIndex out of range: %d", serviceIndex)
	}
	return nodeID + 1 + serviceIndex*layout.ServiceSpan(), nil
}

func ConfigIDWithLayout(layout Layout, idcIndex, productIndex, nodeIndex, serviceIndex, instanceIndex uint32) (uint32, error) {
	serviceID, err := ServiceIDWithLayout(layout, idcIndex, productIndex, nodeIndex, serviceIndex)
	if err != nil {
		return 0, err
	}
	if instanceIndex >= layout.MaxInstancesPerSvc {
		return 0, fmt.Errorf("instanceIndex out of range: %d", instanceIndex)
	}
	return serviceID + 1 + instanceIndex, nil
}

func ConfigIDWithServiceID(serviceID, instanceIndex uint32) uint32 {
	return serviceID + 1 + instanceIndex
}

func ConfigIDsWithLayout(layout Layout, idcIndex, productIndex, nodeIndex, serviceIndex, count uint32) ([]uint32, error) {
	if err := layout.Validate(); err != nil {
		return nil, err
	}
	if count > layout.MaxInstancesPerSvc {
		return nil, fmt.Errorf("count out of range: %d", count)
	}
	base, err := ConfigIDWithLayout(layout, idcIndex, productIndex, nodeIndex, serviceIndex, 0)
	if err != nil {
		return nil, err
	}
	ids := make([]uint32, 0, count)
	for i := uint32(0); i < count; i++ {
		ids = append(ids, base+i)
	}
	return ids, nil
}

func ParseConfigIDWithLayout(layout Layout, configID uint32) (idcIndex, productIndex, nodeIndex, serviceIndex, instanceIndex uint32, err error) {
	if err = layout.Validate(); err != nil {
		return 0, 0, 0, 0, 0, err
	}

	idcIndex = configID / layout.IDCSpan()
	if idcIndex >= layout.MaxIDCs {
		return 0, 0, 0, 0, 0, fmt.Errorf("configID out of IDC range: %d", configID)
	}
	idcID := idcIndex * layout.IDCSpan()
	offsetInIDC := configID - idcID
	if offsetInIDC == 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("configID is an IDC boundary ID: %d", configID)
	}

	productIndex = (offsetInIDC - 1) / layout.ProductSpan()
	if productIndex >= layout.MaxProductsPerIDC {
		return 0, 0, 0, 0, 0, fmt.Errorf("configID out of product range: %d", configID)
	}
	productID := idcID + 1 + productIndex*layout.ProductSpan()
	offsetInProduct := configID - productID
	if offsetInProduct == 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("configID is a product boundary ID: %d", configID)
	}

	nodeIndex = (offsetInProduct - 1) / layout.NodeSpan()
	if nodeIndex >= layout.MaxNodesPerProduct {
		return 0, 0, 0, 0, 0, fmt.Errorf("configID out of node range: %d", configID)
	}
	nodeID := productID + 1 + nodeIndex*layout.NodeSpan()
	offsetInNode := configID - nodeID
	if offsetInNode == 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("configID is a node boundary ID: %d", configID)
	}

	serviceIndex = (offsetInNode - 1) / layout.ServiceSpan()
	if serviceIndex >= layout.MaxServicesPerNode {
		return 0, 0, 0, 0, 0, fmt.Errorf("configID out of service range: %d", configID)
	}
	serviceID := nodeID + 1 + serviceIndex*layout.ServiceSpan()
	offsetInService := configID - serviceID
	if offsetInService == 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf("configID is a service boundary ID: %d", configID)
	}
	instanceIndex = offsetInService - 1
	if instanceIndex >= layout.MaxInstancesPerSvc {
		return 0, 0, 0, 0, 0, fmt.Errorf("configID out of instance range: %d", configID)
	}
	return idcIndex, productIndex, nodeIndex, serviceIndex, instanceIndex, nil
}

func DetectIDKindWithLayout(layout Layout, id uint32) (IDKind, error) {
	if err := layout.Validate(); err != nil {
		return IDKindInvalid, err
	}
	idcIndex := id / layout.IDCSpan()
	if idcIndex >= layout.MaxIDCs {
		return IDKindInvalid, nil
	}
	idcID := idcIndex * layout.IDCSpan()
	if id == idcID {
		return IDKindIDC, nil
	}

	productIndex := (id - idcID - 1) / layout.ProductSpan()
	if productIndex >= layout.MaxProductsPerIDC {
		return IDKindInvalid, nil
	}
	productID := idcID + 1 + productIndex*layout.ProductSpan()
	if id == productID {
		return IDKindProduct, nil
	}

	nodeIndex := (id - productID - 1) / layout.NodeSpan()
	if nodeIndex >= layout.MaxNodesPerProduct {
		return IDKindInvalid, nil
	}
	nodeID := productID + 1 + nodeIndex*layout.NodeSpan()
	if id == nodeID {
		return IDKindNode, nil
	}

	serviceIndex := (id - nodeID - 1) / layout.ServiceSpan()
	if serviceIndex >= layout.MaxServicesPerNode {
		return IDKindInvalid, nil
	}
	serviceID := nodeID + 1 + serviceIndex*layout.ServiceSpan()
	if id == serviceID {
		return IDKindService, nil
	}
	if id-serviceID-1 >= layout.MaxInstancesPerSvc {
		return IDKindInvalid, nil
	}
	return IDKindInstance, nil
}

func IDCID(idcIndex uint32) (uint32, error) {
	return IDCIDWithLayout(DefaultLayout(), idcIndex)
}

func ProductID(idcIndex, productIndex uint32) (uint32, error) {
	return ProductIDWithLayout(DefaultLayout(), idcIndex, productIndex)
}

func NodeID(idcIndex, productIndex, nodeIndex uint32) (uint32, error) {
	return NodeIDWithLayout(DefaultLayout(), idcIndex, productIndex, nodeIndex)
}

func ServiceID(idcIndex, productIndex, nodeIndex, serviceIndex uint32) (uint32, error) {
	return ServiceIDWithLayout(DefaultLayout(), idcIndex, productIndex, nodeIndex, serviceIndex)
}

func ConfigID(idcIndex, productIndex, nodeIndex, serviceIndex, instanceIndex uint32) (uint32, error) {
	return ConfigIDWithLayout(DefaultLayout(), idcIndex, productIndex, nodeIndex, serviceIndex, instanceIndex)
}

func ConfigIDs(idcIndex, productIndex, nodeIndex, serviceIndex, count uint32) ([]uint32, error) {
	return ConfigIDsWithLayout(DefaultLayout(), idcIndex, productIndex, nodeIndex, serviceIndex, count)
}

func ParseConfigID(configID uint32) (idcIndex, productIndex, nodeIndex, serviceIndex, instanceIndex uint32, err error) {
	return ParseConfigIDWithLayout(DefaultLayout(), configID)
}

func DetectIDKind(id uint32) (IDKind, error) {
	return DetectIDKindWithLayout(DefaultLayout(), id)
}
