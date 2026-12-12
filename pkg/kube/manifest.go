package kube

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/wait"
	yamlutil "k8s.io/apimachinery/pkg/util/yaml"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/restmapper"
)

const (
	manifestFieldManager = "ncp"
	createOnlyAnnotation = "ncp.ysp.com/create-only"
)

type manifestOperation string

const (
	manifestOperationApply  manifestOperation = "apply"
	manifestOperationDelete manifestOperation = "delete"
)

func (k *Client) ApplyManifest(ctx context.Context, manifestPath string) error {
	return k.runManifestOperation(ctx, manifestPath, manifestOperationApply)
}

func (k *Client) DeleteManifest(ctx context.Context, manifestPath string) error {
	return k.DeleteManifests(ctx, []string{manifestPath})
}

// DeleteManifests deletes all resources from the supplied manifests in one
// globally ordered operation. This is important for uninstall: CRDs must be
// deleted only after every custom resource from every manifest has been
// removed. Deleting files one at a time can remove a CRD before a later file
// is processed, making the later custom-resource delete fail with a discovery
// "no matches for kind" error.
func (k *Client) DeleteManifests(ctx context.Context, manifestPaths []string) error {
	return k.runManifestOperationPaths(ctx, manifestPaths, manifestOperationDelete)
}

func (k *Client) runManifestOperation(ctx context.Context, manifestPath string, operation manifestOperation) error {
	return k.runManifestOperationPaths(ctx, []string{manifestPath}, operation)
}

func (k *Client) runManifestOperationPaths(ctx context.Context, manifestPaths []string, operation manifestOperation) error {
	if err := k.ensureReady(); err != nil {
		return fmt.Errorf("initialize kubernetes client: %w", err)
	}

	var objects []*unstructured.Unstructured
	for _, manifestPath := range manifestPaths {
		pathObjects, err := loadManifestObjects(manifestPath)
		if err != nil {
			return err
		}
		objects = append(objects, pathObjects...)
	}
	if len(objects) == 0 {
		return fmt.Errorf("no kubernetes resources found in supplied manifests")
	}

	sortManifestObjects(objects, operation)

	dynamicClient, mapper, err := k.newManifestClients()
	if err != nil {
		// install_k8s.sh can atomically replace a kubeconfig after NCP has
		// already initialized. Reload once so both the dynamic client and
		// discovery mapper use the same current CA and credentials.
		if reloadErr := k.Reload(); reloadErr == nil {
			dynamicClient, mapper, err = k.newManifestClients()
		} else {
			err = errors.Join(err, fmt.Errorf("reload kubeconfig: %w", reloadErr))
		}
		if err != nil {
			return fmt.Errorf("build rest mapper failed: %w", err)
		}
	}

	var errs []error
	refreshMapper := false

	for _, object := range objects {
		if err := ctx.Err(); err != nil {
			return err
		}

		if refreshMapper {
			mapper, err = k.newRESTMapper()
			if err != nil {
				return fmt.Errorf("refresh rest mapper failed: %w", err)
			}
			refreshMapper = false
		}

		mapping, err := k.restMapping(mapper, object.GroupVersionKind())
		if err != nil && apimeta.IsNoMatchError(err) {
			mapper, refreshErr := k.newRESTMapper()
			if refreshErr != nil {
				err = errors.Join(err, refreshErr)
			} else {
				mapping, err = k.restMapping(mapper, object.GroupVersionKind())
			}
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s %s failed: %w", operation, describeManifestObject(object), err))
			continue
		}

		var resource dynamic.ResourceInterface
		if mapping.Scope.Name() == apimeta.RESTScopeNameNamespace {
			namespace := object.GetNamespace()
			if namespace == "" {
				namespace = "default"
				object.SetNamespace(namespace)
			}
			resource = dynamicClient.Resource(mapping.Resource).Namespace(namespace)
		} else {
			resource = dynamicClient.Resource(mapping.Resource)
		}

		if operation == manifestOperationApply && isCreateOnly(object) {
			_, getErr := resource.Get(ctx, object.GetName(), metav1.GetOptions{})
			switch {
			case getErr == nil:
				continue
			case !apierrors.IsNotFound(getErr):
				errs = append(errs, fmt.Errorf("check create-only %s failed: %w", describeManifestObject(object), getErr))
				continue
			}
		}

		switch operation {
		case manifestOperationApply:
			err = applyManifestObject(ctx, resource, object)
		case manifestOperationDelete:
			err = deleteManifestObject(ctx, resource, object)
		default:
			err = fmt.Errorf("unsupported manifest operation: %s", operation)
		}

		if err != nil {
			errs = append(errs, fmt.Errorf("%s %s failed: %w", operation, describeManifestObject(object), err))
			continue
		}

		if operation == manifestOperationApply && isCustomResourceDefinition(object) {
			if waitErr := waitForCRDEstablished(ctx, resource, object.GetName(), 30*time.Second); waitErr != nil {
				errs = append(errs, fmt.Errorf("wait for %s failed: %w", describeManifestObject(object), waitErr))
				continue
			}
			refreshMapper = true
		}
	}

	return errors.Join(errs...)
}

func waitForCRDEstablished(ctx context.Context, resource dynamic.ResourceInterface, name string, timeout time.Duration) error {
	return wait.PollUntilContextTimeout(ctx, 200*time.Millisecond, timeout, true, func(ctx context.Context) (bool, error) {
		object, err := resource.Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return false, err
		}
		return crdEstablishedState(object)
	})
}

func crdEstablishedState(object *unstructured.Unstructured) (bool, error) {
	conditions, _, _ := unstructured.NestedSlice(object.Object, "status", "conditions")
	for _, item := range conditions {
		condition, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		conditionType, _, _ := unstructured.NestedString(condition, "type")
		status, _, _ := unstructured.NestedString(condition, "status")
		if conditionType == "NamesAccepted" && status == "False" {
			reason, _, _ := unstructured.NestedString(condition, "reason")
			message, _, _ := unstructured.NestedString(condition, "message")
			return false, fmt.Errorf("CRD name rejected: %s: %s", reason, message)
		}
		if conditionType == "Established" && status == "True" {
			return true, nil
		}
	}
	return false, nil
}

func applyManifestObject(ctx context.Context, resource dynamic.ResourceInterface, object *unstructured.Unstructured) error {
	data, err := json.Marshal(object.Object)
	if err != nil {
		return fmt.Errorf("marshal object failed: %w", err)
	}

	_, err = resource.Patch(ctx, object.GetName(), types.ApplyPatchType, data, metav1.PatchOptions{
		FieldManager: manifestFieldManager,
	})
	if shouldForceApplyRetry(err) {
		force := true
		_, err = resource.Patch(ctx, object.GetName(), types.ApplyPatchType, data, metav1.PatchOptions{
			FieldManager: manifestFieldManager,
			Force:        &force,
		})
	}
	return err
}

func shouldForceApplyRetry(err error) bool {
	return apierrors.IsConflict(err)
}

func deleteManifestObject(ctx context.Context, resource dynamic.ResourceInterface, object *unstructured.Unstructured) error {
	propagation := metav1.DeletePropagationBackground
	err := resource.Delete(ctx, object.GetName(), metav1.DeleteOptions{
		PropagationPolicy: &propagation,
	})
	if apierrors.IsNotFound(err) {
		return nil
	}
	return err
}

func loadManifestObjects(manifestPath string) ([]*unstructured.Unstructured, error) {
	files, err := collectManifestFiles(manifestPath)
	if err != nil {
		return nil, err
	}

	var objects []*unstructured.Unstructured
	for _, file := range files {
		fileObjects, err := loadManifestObjectsFromFile(file)
		if err != nil {
			return nil, err
		}
		objects = append(objects, fileObjects...)
	}

	if len(objects) == 0 {
		return nil, fmt.Errorf("no kubernetes resources found in %s", manifestPath)
	}

	return objects, nil
}

func collectManifestFiles(manifestPath string) ([]string, error) {
	info, err := os.Stat(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("stat manifest path %s failed: %w", manifestPath, err)
	}

	if !info.IsDir() {
		return []string{manifestPath}, nil
	}

	entries, err := os.ReadDir(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("read manifest directory %s failed: %w", manifestPath, err)
	}

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !isManifestFile(entry.Name()) {
			continue
		}
		files = append(files, filepath.Join(manifestPath, entry.Name()))
	}

	sort.Strings(files)
	return files, nil
}

func isManifestFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".yaml", ".yml", ".json":
		return true
	default:
		return false
	}
}

func loadManifestObjectsFromFile(filePath string) ([]*unstructured.Unstructured, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("open manifest file %s failed: %w", filePath, err)
	}
	defer file.Close()

	decoder := yamlutil.NewYAMLOrJSONDecoder(bufio.NewReader(file), 4096)
	objects := make([]*unstructured.Unstructured, 0)

	for {
		var raw map[string]interface{}
		if err := decoder.Decode(&raw); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("decode manifest file %s failed: %w", filePath, err)
		}

		if len(raw) == 0 {
			continue
		}

		object := &unstructured.Unstructured{Object: raw}
		expandedObjects, err := expandManifestObject(object)
		if err != nil {
			return nil, fmt.Errorf("parse manifest file %s failed: %w", filePath, err)
		}
		objects = append(objects, expandedObjects...)
	}

	return objects, nil
}

func expandManifestObject(object *unstructured.Unstructured) ([]*unstructured.Unstructured, error) {
	if object.GetAPIVersion() == "" || object.GetKind() == "" {
		return nil, fmt.Errorf("manifest is missing apiVersion or kind")
	}

	if object.IsList() {
		list, err := object.ToList()
		if err != nil {
			return nil, fmt.Errorf("convert list manifest failed: %w", err)
		}

		objects := make([]*unstructured.Unstructured, 0, len(list.Items))
		for i := range list.Items {
			item := list.Items[i]
			expanded, err := expandManifestObject(&item)
			if err != nil {
				return nil, err
			}
			objects = append(objects, expanded...)
		}
		return objects, nil
	}

	if object.GetName() == "" {
		return nil, fmt.Errorf("resource %s/%s is missing metadata.name", object.GetAPIVersion(), object.GetKind())
	}

	return []*unstructured.Unstructured{object}, nil
}

func sortManifestObjects(objects []*unstructured.Unstructured, operation manifestOperation) {
	sort.SliceStable(objects, func(i, j int) bool {
		left := manifestSortPriority(objects[i], operation)
		right := manifestSortPriority(objects[j], operation)
		if left != right {
			return left < right
		}

		leftGVK := objects[i].GroupVersionKind()
		rightGVK := objects[j].GroupVersionKind()
		if leftGVK.Group != rightGVK.Group {
			return leftGVK.Group < rightGVK.Group
		}
		if leftGVK.Version != rightGVK.Version {
			return leftGVK.Version < rightGVK.Version
		}
		if leftGVK.Kind != rightGVK.Kind {
			return leftGVK.Kind < rightGVK.Kind
		}
		if objects[i].GetNamespace() != objects[j].GetNamespace() {
			return objects[i].GetNamespace() < objects[j].GetNamespace()
		}
		return objects[i].GetName() < objects[j].GetName()
	})
}

func manifestSortPriority(object *unstructured.Unstructured, operation manifestOperation) int {
	switch operation {
	case manifestOperationDelete:
		switch {
		case isCustomResourceDefinition(object):
			return 3
		case isNamespace(object):
			return 2
		case object.GetNamespace() == "":
			return 1
		default:
			return 0
		}
	default:
		switch {
		case isCustomResourceDefinition(object):
			return 0
		case isNamespace(object):
			return 1
		case object.GetNamespace() == "":
			return 2
		default:
			return 3
		}
	}
}

func isCustomResourceDefinition(object *unstructured.Unstructured) bool {
	gvk := object.GroupVersionKind()
	return gvk.Group == "apiextensions.k8s.io" && gvk.Kind == "CustomResourceDefinition"
}

func isNamespace(object *unstructured.Unstructured) bool {
	gvk := object.GroupVersionKind()
	return gvk.Group == "" && gvk.Kind == "Namespace"
}

func isCreateOnly(object *unstructured.Unstructured) bool {
	return strings.EqualFold(object.GetAnnotations()[createOnlyAnnotation], "true")
}

func describeManifestObject(object *unstructured.Unstructured) string {
	gvk := object.GroupVersionKind()
	parts := []string{gvk.GroupVersion().String(), gvk.Kind, object.GetName()}
	if namespace := object.GetNamespace(); namespace != "" {
		parts = append(parts, "namespace="+namespace)
	}
	return strings.Join(parts, "/")
}

func (k *Client) newRESTMapper() (apimeta.RESTMapper, error) {
	config := k.restConfig()
	if config == nil {
		return nil, errors.New("Kubernetes REST config is not initialized")
	}
	return newRESTMapperForConfig(config)
}

func newRESTMapperForConfig(config *rest.Config) (apimeta.RESTMapper, error) {
	discoveryClient, err := discovery.NewDiscoveryClientForConfig(config)
	if err != nil {
		return nil, err
	}

	groupResources, err := restmapper.GetAPIGroupResources(discoveryClient)
	if err != nil {
		return nil, err
	}

	return restmapper.NewDiscoveryRESTMapper(groupResources), nil
}

func (k *Client) newManifestClients() (dynamic.Interface, apimeta.RESTMapper, error) {
	config := k.restConfig()
	if config == nil {
		return nil, nil, errors.New("Kubernetes REST config is not initialized")
	}
	dynamicClient, err := dynamic.NewForConfig(config)
	if err != nil {
		return nil, nil, fmt.Errorf("create dynamic client failed: %w", err)
	}
	mapper, err := newRESTMapperForConfig(config)
	if err != nil {
		return nil, nil, err
	}
	return dynamicClient, mapper, nil
}

func (k *Client) restMapping(mapper apimeta.RESTMapper, gvk schema.GroupVersionKind) (*apimeta.RESTMapping, error) {
	return mapper.RESTMapping(gvk.GroupKind(), gvk.Version)
}
