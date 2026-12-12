package kube

import (
	"context"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (k *Client) GetDaemonSetListByNamespace(namespace string) (*appsv1.DaemonSetList, error) {
	if err := k.ensureReady(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(k.ctx, time.Duration(k.timeout)*time.Second)
	defer cancel()

	return k.ks.AppsV1().DaemonSets(namespace).List(ctx, metav1.ListOptions{})
}
func (k *Client) GetDaemonSetByNamespace(namespace, daemonset string) (*appsv1.DaemonSet, error) {
	if err := k.ensureReady(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(k.ctx, time.Duration(k.timeout)*time.Second)
	defer cancel()

	return k.ks.AppsV1().DaemonSets(namespace).Get(ctx, daemonset, metav1.GetOptions{})
}
