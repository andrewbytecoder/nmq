package kube

import (
	"context"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (k *Client) GetStatefulSetListByNamespace(namespace string) (*appsv1.StatefulSetList, error) {
	if err := k.ensureReady(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(k.ctx, time.Duration(k.timeout)*time.Second)
	defer cancel()

	return k.ks.AppsV1().StatefulSets(namespace).List(ctx, metav1.ListOptions{})
}

func (k *Client) GetStatefulSetByNamespace(namespace, statefulSet string) (*appsv1.StatefulSet, error) {
	if err := k.ensureReady(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(k.ctx, time.Duration(k.timeout)*time.Second)
	defer cancel()

	return k.ks.AppsV1().StatefulSets(namespace).Get(ctx, statefulSet, metav1.GetOptions{})
}
