package kube

import (
	"context"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (k *Client) GetDeploymentListByNamespace(namespace string) (*appsv1.DeploymentList, error) {
	if err := k.ensureReady(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(k.ctx, time.Duration(k.timeout)*time.Second)
	defer cancel()

	return k.ks.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
}

func (k *Client) GetDeploymentByNamespace(namespace, deployment string) (*appsv1.Deployment, error) {
	if err := k.ensureReady(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(k.ctx, time.Duration(k.timeout)*time.Second)
	defer cancel()
	return k.ks.AppsV1().Deployments(namespace).Get(ctx, deployment, metav1.GetOptions{})
}
