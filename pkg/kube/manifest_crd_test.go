package kube

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

func TestCRDEstablishedState(t *testing.T) {
	object := crdWithConditions("widgets.example.com", []interface{}{
		map[string]interface{}{"type": "Established", "status": "True"},
	})
	established, err := crdEstablishedState(object)
	if err != nil || !established {
		t.Fatalf("crdEstablishedState = %v, %v", established, err)
	}
}

func TestCRDEstablishedStateRejectsInvalidName(t *testing.T) {
	object := crdWithConditions("widgets.example.com", []interface{}{
		map[string]interface{}{"type": "NamesAccepted", "status": "False", "reason": "NameConflict", "message": "already exists"},
	})
	_, err := crdEstablishedState(object)
	if err == nil || !strings.Contains(err.Error(), "NameConflict") {
		t.Fatalf("error = %v, want name rejection", err)
	}
}

func TestIsCreateOnly(t *testing.T) {
	object := &unstructured.Unstructured{}
	object.SetAnnotations(map[string]string{createOnlyAnnotation: "true"})
	if !isCreateOnly(object) {
		t.Fatal("expected create-only annotation to be recognized")
	}
	object.SetAnnotations(map[string]string{createOnlyAnnotation: "false"})
	if isCreateOnly(object) {
		t.Fatal("false create-only annotation must not be recognized")
	}
}

func TestShouldForceApplyRetryOnlyForConflict(t *testing.T) {
	conflict := apierrors.NewConflict(schema.GroupResource{Group: "apps", Resource: "deployments"}, "nginx", errors.New("owned"))
	if !shouldForceApplyRetry(conflict) {
		t.Fatal("Kubernetes conflict must trigger force retry")
	}
	if shouldForceApplyRetry(apierrors.NewNotFound(schema.GroupResource{Resource: "pods"}, "missing")) {
		t.Fatal("not found must not trigger force retry")
	}
	if shouldForceApplyRetry(errors.New("invalid manifest")) {
		t.Fatal("ordinary invalid error must not trigger force retry")
	}
}

func TestSortManifestObjectsDeleteOrdersCRDsAfterResourcesAcrossFiles(t *testing.T) {
	root := t.TempDir()
	resourcePath := filepath.Join(root, "a-resources.yaml")
	crdPath := filepath.Join(root, "z-crds.yaml")
	if err := os.WriteFile(resourcePath, []byte(`apiVersion: k8s.nginx.org/v1alpha1
kind: GlobalConfiguration
metadata:
  name: nginx-global-configuration
  namespace: mcs
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(crdPath, []byte(`apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: globalconfigurations.k8s.nginx.org
`), 0o600); err != nil {
		t.Fatal(err)
	}
	resources, err := loadManifestObjects(resourcePath)
	if err != nil {
		t.Fatal(err)
	}
	crds, err := loadManifestObjects(crdPath)
	if err != nil {
		t.Fatal(err)
	}
	objects := append(resources, crds...)
	sortManifestObjects(objects, manifestOperationDelete)
	if got := objects[0].GetKind(); got != "GlobalConfiguration" {
		t.Fatalf("first delete kind = %q, want custom resource before CRD", got)
	}
	if got := objects[len(objects)-1].GetKind(); got != "CustomResourceDefinition" {
		t.Fatalf("last delete kind = %q, want CRD", got)
	}
}

func crdWithConditions(name string, conditions []interface{}) *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: map[string]interface{}{
		"apiVersion": "apiextensions.k8s.io/v1",
		"kind":       "CustomResourceDefinition",
		"metadata":   map[string]interface{}{"name": name},
		"status":     map[string]interface{}{"conditions": conditions},
	}}
}
