package kube

import (
	"context"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (k *Client) GetNodeInfo() (*corev1.NodeList, error) {
	if err := k.ensureReady(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(k.ctx, time.Duration(k.timeout)*time.Second)
	defer cancel()

	// 获取所有的node
	listItem, err := k.ks.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	return listItem, err
}

func (k *Client) GetNodeInfoByLabel(labelSelector string) (*corev1.NodeList, error) {
	if err := k.ensureReady(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(k.ctx, time.Duration(k.timeout)*time.Second)
	defer cancel()
	return k.ks.CoreV1().Nodes().List(ctx, metav1.ListOptions{
		LabelSelector: labelSelector,
	})
}
