package configid

import (
	"fmt"
	"sort"

	"go.uber.org/zap"
)

const defaultReservedConfigID uint32 = 30

type Generator struct {
	layout           Layout
	reservedConfigID uint32
	idcIndex         map[string]int
	productIndex     map[string]int
	nodeIndex        map[string]int
	serviceIndex     map[string]int
}

func NewGenerator(layout Layout) *Generator {
	return NewGeneratorWithReservedConfigID(layout, defaultReservedConfigID)
}

func NewGeneratorWithReservedConfigID(layout Layout, reservedConfigID uint32) *Generator {
	return &Generator{
		layout:           layout,
		reservedConfigID: reservedConfigID,
		idcIndex:         make(map[string]int),
		productIndex:     make(map[string]int),
		nodeIndex:        make(map[string]int),
		serviceIndex:     make(map[string]int),
	}
}

func (g *Generator) Show(log *zap.Logger) {
	log.Info("config id indexes", zap.Any("idcIndex", g.idcIndex),
		zap.Any("productIndex", g.productIndex), zap.Any("nodeIndex", g.nodeIndex), zap.Any("serviceIndex", g.serviceIndex),
		zap.Uint32("reservedConfigID", g.reservedConfigID))
}

func (g *Generator) ConstructIdcIndexBySlice(idcs []string) error {
	g.idcIndex = buildIndex(idcs)
	return nil
}

func (g *Generator) ConstructProductIndexBySlice(products []string) error {
	g.productIndex = buildIndex(products)
	return nil
}

func (g *Generator) ConstructNodeIndexBySlice(nodes []string) error {
	g.nodeIndex = buildIndex(nodes)
	return nil
}

func (g *Generator) ConstructServiceIndexBySlice(services []string) error {
	g.serviceIndex = buildIndex(services)
	return nil
}

func buildIndex(values []string) map[string]int {
	values = append([]string(nil), values...)
	sort.Strings(values)
	index := make(map[string]int, len(values))
	for i, value := range values {
		index[value] = i
	}
	return index
}

func (g *Generator) GenerateProductID(idcName, productName string) (uint32, error) {
	idcIndex, productIndex, err := g.baseIndexes(idcName, productName)
	if err != nil {
		return 0, err
	}
	id, err := ProductIDWithLayout(g.layout, uint32(idcIndex), uint32(productIndex))
	return g.offsetID(id), err
}

func (g *Generator) GenerateNodeID(idcName, productName, nodeName string) (uint32, error) {
	idcIndex, productIndex, err := g.baseIndexes(idcName, productName)
	if err != nil {
		return 0, err
	}
	nodeIndex, ok := g.nodeIndex[nodeName]
	if !ok {
		return 0, fmt.Errorf("get node name index failed, nodeName %s, nodeIndex %v", nodeName, g.nodeIndex)
	}
	id, err := NodeIDWithLayout(g.layout, uint32(idcIndex), uint32(productIndex), uint32(nodeIndex))
	return g.offsetID(id), err
}

func (g *Generator) GenerateServiceIDs(idcName, productName, nodeName string, serviceKeys []string) (map[string]uint32, error) {
	idcIndex, productIndex, err := g.baseIndexes(idcName, productName)
	if err != nil {
		return nil, err
	}
	nodeIndex, ok := g.nodeIndex[nodeName]
	if !ok {
		return nil, fmt.Errorf("get node name index failed, nodeName %s, nodeIndex %v", nodeName, g.nodeIndex)
	}
	unique := make(map[string]struct{}, len(serviceKeys))
	for _, key := range serviceKeys {
		unique[key] = struct{}{}
	}
	keys := make([]string, 0, len(unique))
	for key := range unique {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	ids := make(map[string]uint32, len(keys))
	for i, key := range keys {
		id, err := ServiceIDWithLayout(g.layout, uint32(idcIndex), uint32(productIndex), uint32(nodeIndex), uint32(i))
		if err != nil {
			return nil, fmt.Errorf("generate serviceId failed: %w", err)
		}
		ids[key] = g.offsetID(id)
	}
	return ids, nil
}

func (g *Generator) GenerateServiceIndex(idcName, productName, nodeName string) (map[string]uint32, error) {
	idcIndex, productIndex, err := g.baseIndexes(idcName, productName)
	if err != nil {
		return nil, err
	}
	nodeIndex, ok := g.nodeIndex[nodeName]
	if !ok {
		return nil, fmt.Errorf("get node name index failed, nodeName %s, nodeIndex %v", nodeName, g.nodeIndex)
	}
	ids := make(map[string]uint32, len(g.serviceIndex))
	for key, serviceIndex := range g.serviceIndex {
		id, err := ServiceIDWithLayout(g.layout, uint32(idcIndex), uint32(productIndex), uint32(nodeIndex), uint32(serviceIndex))
		if err != nil {
			return nil, fmt.Errorf("generate serviceId failed: %w", err)
		}
		ids[key] = g.offsetID(id)
	}
	return ids, nil
}

func (g *Generator) baseIndexes(idcName, productName string) (int, int, error) {
	idcIndex, ok := g.idcIndex[idcName]
	if !ok {
		return 0, 0, fmt.Errorf("get idc name index failed, idcName %s, idcIndex %v", idcName, g.idcIndex)
	}
	productIndex, ok := g.productIndex[productName]
	if !ok {
		return 0, 0, fmt.Errorf("get product name index failed, productName %s, productIndex %v", productName, g.productIndex)
	}
	return idcIndex, productIndex, nil
}

func (g *Generator) offsetID(id uint32) uint32 {
	return id + g.reservedConfigID
}
