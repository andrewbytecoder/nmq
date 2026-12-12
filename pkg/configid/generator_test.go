package configid

import "testing"

func TestGeneratorAppliesLayoutAndReservedOffset(t *testing.T) {
	generator := NewGenerator(Layout{
		MaxIDCs: 8, MaxProductsPerIDC: 8, MaxNodesPerProduct: 8,
		MaxServicesPerNode: 256, MaxInstancesPerSvc: 32,
	})
	_ = generator.ConstructIdcIndexBySlice([]string{"dc1"})
	_ = generator.ConstructProductIndexBySlice([]string{"product1"})
	_ = generator.ConstructNodeIndexBySlice([]string{"node1"})

	productID, err := generator.GenerateProductID("dc1", "product1")
	if err != nil || productID != 31 {
		t.Fatalf("GenerateProductID() = %d, %v; want 31, nil", productID, err)
	}
	nodeID, err := generator.GenerateNodeID("dc1", "product1", "node1")
	if err != nil || nodeID != 32 {
		t.Fatalf("GenerateNodeID() = %d, %v; want 32, nil", nodeID, err)
	}
	serviceIDs, err := generator.GenerateServiceIDs("dc1", "product1", "node1", []string{"svc-b", "svc-a"})
	if err != nil {
		t.Fatalf("GenerateServiceIDs() error = %v", err)
	}
	if serviceIDs["svc-a"] != 33 || serviceIDs["svc-b"] != 66 {
		t.Fatalf("service IDs = %v, want svc-a=33 svc-b=66", serviceIDs)
	}
}

func TestLayoutRejectsOutOfRangeValues(t *testing.T) {
	layout := Layout{MaxIDCs: 9, MaxProductsPerIDC: 8, MaxNodesPerProduct: 8, MaxServicesPerNode: 256, MaxInstancesPerSvc: 32}
	if err := layout.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want MaxIDCs error")
	}
}

func TestDetectIDKindWithLayout(t *testing.T) {
	layout := Layout{MaxIDCs: 2, MaxProductsPerIDC: 2, MaxNodesPerProduct: 2, MaxServicesPerNode: 4, MaxInstancesPerSvc: 5}
	serviceID, err := ServiceIDWithLayout(layout, 1, 1, 1, 2)
	if err != nil {
		t.Fatalf("ServiceIDWithLayout() error = %v", err)
	}
	configID := ConfigIDWithServiceID(serviceID, 2)
	kind, err := DetectIDKindWithLayout(layout, configID)
	if err != nil || kind != IDKindInstance {
		t.Fatalf("DetectIDKindWithLayout() = %s, %v; want Instance, nil", kind, err)
	}
	idc, product, node, service, instance, err := ParseConfigIDWithLayout(layout, configID)
	if err != nil {
		t.Fatalf("ParseConfigIDWithLayout() error = %v", err)
	}
	if idc != 1 || product != 1 || node != 1 || service != 2 || instance != 2 {
		t.Fatalf("parsed indexes = (%d,%d,%d,%d,%d)", idc, product, node, service, instance)
	}
}
