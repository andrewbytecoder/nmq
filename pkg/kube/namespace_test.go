package kube

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path"
	"reflect"
	"sort"
	"testing"

	"go.uber.org/zap"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func TestCheckNamespaceReturnsFalseForNotFound(t *testing.T) {
	client, _ := testNamespaceClient(t)
	exists, err := client.CheckNamespace("mcs")
	if err != nil {
		t.Fatalf("CheckNamespace returned error: %v", err)
	}
	if exists {
		t.Fatal("namespace unexpectedly exists")
	}
}

func TestEnsureNamespaceCreatesOnce(t *testing.T) {
	client, createCount := testNamespaceClient(t)
	created, err := client.EnsureNamespace(context.Background(), "mcs")
	if err != nil {
		t.Fatalf("EnsureNamespace returned error: %v", err)
	}
	if !created {
		t.Fatal("first EnsureNamespace call did not create namespace")
	}
	if _, err := client.ks.CoreV1().Namespaces().Get(context.Background(), "mcs", metav1.GetOptions{}); err != nil {
		t.Fatalf("created namespace is missing: %v", err)
	}

	created, err = client.EnsureNamespace(context.Background(), "mcs")
	if err != nil {
		t.Fatalf("second EnsureNamespace returned error: %v", err)
	}
	if created {
		t.Fatal("second EnsureNamespace call reported a duplicate creation")
	}
	if *createCount != 1 {
		t.Fatalf("namespace create calls = %d, want 1", *createCount)
	}
}

func TestEnsureNamespaceRejectsEmptyName(t *testing.T) {
	client, _ := testNamespaceClient(t)
	if _, err := client.EnsureNamespace(context.Background(), " "); err == nil {
		t.Fatal("EnsureNamespace accepted an empty namespace")
	}
}

func TestDeleteProductNamespacesDeletesExactAndDerivedNamespaces(t *testing.T) {
	client, listNamespaces := testNamespaceDeletionClient(t, []string{"mcs", "mcs--one", "mcs--two", "mcs-other", "base-services"})
	deleted, err := client.DeleteProductNamespaces(context.Background(), "mcs")
	if err != nil {
		t.Fatalf("DeleteProductNamespaces() error = %v", err)
	}
	want := []string{"mcs--one", "mcs--two", "mcs"}
	if !reflect.DeepEqual(deleted, want) {
		t.Fatalf("deleted namespaces = %v, want %v", deleted, want)
	}
	remainingNames := listNamespaces()
	sort.Strings(remainingNames)
	if wantRemaining := []string{"base-services", "mcs-other"}; !reflect.DeepEqual(remainingNames, wantRemaining) {
		t.Fatalf("remaining namespaces = %v, want %v", remainingNames, wantRemaining)
	}
}

func testNamespaceDeletionClient(t *testing.T, initial []string) (*Client, func() []string) {
	t.Helper()
	namespaces := make(map[string]bool, len(initial))
	for _, name := range initial {
		namespaces[name] = true
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/namespaces":
			list := corev1.NamespaceList{TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "NamespaceList"}}
			for name := range namespaces {
				list.Items = append(list.Items, corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name}})
			}
			_ = json.NewEncoder(w).Encode(&list)
		case r.Method == http.MethodGet:
			name := path.Base(r.URL.Path)
			if !namespaces[name] {
				w.WriteHeader(http.StatusNotFound)
				_, _ = fmt.Fprintf(w, `{"kind":"Status","apiVersion":"v1","status":"Failure","reason":"NotFound","details":{"name":%q,"kind":"namespaces"},"code":404}`, name)
				return
			}
			_ = json.NewEncoder(w).Encode(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name}})
		case r.Method == http.MethodDelete:
			delete(namespaces, path.Base(r.URL.Path))
			_ = json.NewEncoder(w).Encode(map[string]any{"kind": "Status", "apiVersion": "v1", "status": "Success"})
		default:
			http.Error(w, "unexpected request", http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	config := &rest.Config{Host: server.URL, ContentConfig: rest.ContentConfig{ContentType: "application/json", AcceptContentTypes: "application/json"}}
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		t.Fatal(err)
	}
	listNamespaces := func() []string {
		result := make([]string, 0, len(namespaces))
		for name := range namespaces {
			result = append(result, name)
		}
		return result
	}
	return &Client{ctx: context.Background(), ks: clientset, log: zap.NewNop(), timeout: 5, config: config}, listNamespaces
}

func TestDeleteProductNamespacesRejectsEmptyProductName(t *testing.T) {
	client := &Client{}
	if _, err := client.DeleteProductNamespaces(context.Background(), " "); err == nil {
		t.Fatal("DeleteProductNamespaces() accepted an empty product name")
	}
}

func testNamespaceClient(t *testing.T) (*Client, *int) {
	t.Helper()
	namespaces := make(map[string]bool)
	createCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path != "/api/v1/namespaces":
			name := path.Base(r.URL.Path)
			if !namespaces[name] {
				w.WriteHeader(http.StatusNotFound)
				_, _ = fmt.Fprintf(w, `{"kind":"Status","apiVersion":"v1","status":"Failure","reason":"NotFound","details":{"name":%q,"kind":"namespaces"},"code":404}`, name)
				return
			}
			_ = json.NewEncoder(w).Encode(&corev1.Namespace{
				TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "Namespace"},
				ObjectMeta: metav1.ObjectMeta{Name: name},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/namespaces":
			var namespace corev1.Namespace
			if err := json.NewDecoder(r.Body).Decode(&namespace); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			namespaces[namespace.Name] = true
			createCount++
			namespace.TypeMeta = metav1.TypeMeta{APIVersion: "v1", Kind: "Namespace"}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(&namespace)
		default:
			http.Error(w, "unexpected request", http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)

	config := &rest.Config{
		Host: server.URL,
		ContentConfig: rest.ContentConfig{
			ContentType:        "application/json",
			AcceptContentTypes: "application/json",
		},
	}
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		t.Fatalf("create kubernetes client: %v", err)
	}
	return &Client{
		ctx:     context.Background(),
		ks:      clientset,
		log:     zap.NewNop(),
		timeout: 5,
		config:  config,
	}, &createCount
}
