package kube

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestUpdatePodTemplateImagesMatchesContainerAndRepositoryNames(t *testing.T) {
	containers := []corev1.Container{
		{Name: "wp", Image: "old.example/ysp/wp:V1"},
		{Name: "sidecar", Image: "old.example/hbp/alpine:V1"},
	}
	err := updatePodTemplateImages(&containers, []string{
		"harbor.example/ysp/wp:V2", "harbor.example/hbp/alpine:V2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if containers[0].Image != "harbor.example/ysp/wp:V2" || containers[1].Image != "harbor.example/hbp/alpine:V2" {
		t.Fatalf("containers=%#v", containers)
	}
}
