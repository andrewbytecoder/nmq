package kube

import (
	"context"
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (k *Client) UpdateWorkloadImages(ctx context.Context, namespace, workloadName string, images []string) error {
	if err := k.ensureReady(); err != nil {
		return err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if deployment, err := k.ks.AppsV1().Deployments(namespace).Get(ctx, workloadName, metav1.GetOptions{}); err == nil {
		if err := updatePodTemplateImages(&deployment.Spec.Template.Spec.Containers, images); err != nil {
			return err
		}
		_, err = k.ks.AppsV1().Deployments(namespace).Update(ctx, deployment, metav1.UpdateOptions{})
		return err
	} else if !apierrors.IsNotFound(err) {
		return err
	}
	if statefulSet, err := k.ks.AppsV1().StatefulSets(namespace).Get(ctx, workloadName, metav1.GetOptions{}); err == nil {
		if err := updatePodTemplateImages(&statefulSet.Spec.Template.Spec.Containers, images); err != nil {
			return err
		}
		_, err = k.ks.AppsV1().StatefulSets(namespace).Update(ctx, statefulSet, metav1.UpdateOptions{})
		return err
	} else if !apierrors.IsNotFound(err) {
		return err
	}
	if daemonSet, err := k.ks.AppsV1().DaemonSets(namespace).Get(ctx, workloadName, metav1.GetOptions{}); err == nil {
		if err := updatePodTemplateImages(&daemonSet.Spec.Template.Spec.Containers, images); err != nil {
			return err
		}
		_, err = k.ks.AppsV1().DaemonSets(namespace).Update(ctx, daemonSet, metav1.UpdateOptions{})
		return err
	} else if !apierrors.IsNotFound(err) {
		return err
	}
	return fmt.Errorf("workload %s/%s not found", namespace, workloadName)
}

func updatePodTemplateImages(containers *[]corev1.Container, images []string) error {
	if len(images) == 0 {
		return fmt.Errorf("replacement image list is empty")
	}
	byName := make(map[string]string, len(images))
	for _, image := range images {
		byName[imageName(image)] = image
	}
	changed := false
	for index := range *containers {
		container := &(*containers)[index]
		target := byName[container.Name]
		if target == "" {
			target = byName[imageName(container.Image)]
		}
		if target == "" && len(images) == 1 && index == 0 {
			target = images[0]
		}
		if target != "" {
			container.Image = target
			changed = true
		}
	}
	if !changed {
		return fmt.Errorf("no workload container matched replacement images")
	}
	return nil
}

func imageName(image string) string {
	withoutDigest := strings.SplitN(image, "@", 2)[0]
	lastSlash := strings.LastIndex(withoutDigest, "/")
	lastColon := strings.LastIndex(withoutDigest, ":")
	if lastColon > lastSlash {
		withoutDigest = withoutDigest[:lastColon]
	}
	if index := strings.LastIndex(withoutDigest, "/"); index >= 0 {
		return withoutDigest[index+1:]
	}
	return withoutDigest
}
