package kube

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func TestWaitForPodPrefixReady(t *testing.T) {
	var ready atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		pod := corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: "cp-40-abc", Namespace: "mcs"},
			Status:     corev1.PodStatus{Phase: corev1.PodPending},
		}
		if ready.Load() {
			pod.Status.Phase = corev1.PodRunning
			pod.Status.ContainerStatuses = []corev1.ContainerStatus{{Ready: true}}
		}
		_ = json.NewEncoder(w).Encode(&corev1.PodList{
			TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "PodList"}, Items: []corev1.Pod{pod},
		})
	}))
	defer server.Close()
	config := &rest.Config{Host: server.URL, ContentConfig: rest.ContentConfig{ContentType: "application/json", AcceptContentTypes: "application/json"}}
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		t.Fatal(err)
	}
	client := &Client{ctx: context.Background(), ks: clientset, log: zap.NewNop(), timeout: 5, config: config}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go func() {
		time.Sleep(100 * time.Millisecond)
		ready.Store(true)
	}()
	if err := client.WaitForPodPrefixReady(ctx, "mcs", "cp-40-"); err != nil {
		t.Fatal(err)
	}
}

func TestWaitForPodPrefixReadyIncludesImagePullDiagnostics(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "grafana-abc", Namespace: "base-services"},
		Status: corev1.PodStatus{Phase: corev1.PodPending, ContainerStatuses: []corev1.ContainerStatus{{
			Name: "grafana", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{
				Reason: "ImagePullBackOff", Message: `Back-off pulling image "registry/grafana:bad"`,
			}},
		}}},
	}
	event := &corev1.Event{
		ObjectMeta: metav1.ObjectMeta{Name: "grafana-pull", Namespace: "base-services"},
		Type:       corev1.EventTypeWarning, Reason: "Failed", Message: `Failed to pull image "registry/grafana:bad"`,
		InvolvedObject: corev1.ObjectReference{Kind: "Pod", Name: pod.Name, Namespace: pod.Namespace},
		LastTimestamp:  metav1.NewTime(time.Now()),
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(request.URL.Path, "/events") {
			_ = json.NewEncoder(w).Encode(&corev1.EventList{
				TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "EventList"}, Items: []corev1.Event{*event},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(&corev1.PodList{
			TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "PodList"}, Items: []corev1.Pod{*pod},
		})
	}))
	defer server.Close()
	config := &rest.Config{Host: server.URL, ContentConfig: rest.ContentConfig{ContentType: "application/json", AcceptContentTypes: "application/json"}}
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		t.Fatal(err)
	}
	client := &Client{ctx: context.Background(), ks: clientset, log: zap.NewNop(), config: config}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err = client.WaitForPodPrefixReady(ctx, "base-services", "grafana-")
	if err == nil {
		t.Fatal("expected readiness timeout")
	}
	message := err.Error()
	for _, expected := range []string{"grafana-abc", "ImagePullBackOff", "registry/grafana:bad", "event grafana-abc/Failed"} {
		if !strings.Contains(message, expected) {
			t.Fatalf("error %q does not contain %q", message, expected)
		}
	}
}
