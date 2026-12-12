package kube

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"go.uber.org/zap"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"
)

// GetAllNamespace 获取所有的namespace
func (k *Client) GetAllNamespace() ([]string, error) {
	if err := k.ensureReady(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(k.ctx, time.Duration(k.timeout)*time.Second)
	defer cancel()

	// 获取所有的namespace
	listItem, err := k.ks.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		k.log.Error("GetAllNamespace error", zap.Error(err))
		return nil, err
	}
	allNamespace := make([]string, 0)
	for _, item := range listItem.Items {
		allNamespace = append(allNamespace, item.Name)
	}
	return allNamespace, nil
}

// DeleteProductNamespaces deletes the exact product namespace and any
// Java-compatible derived namespaces named <productName>--*.
func (k *Client) DeleteProductNamespaces(ctx context.Context, productName string) ([]string, error) {
	productName = strings.TrimSpace(productName)
	if productName == "" {
		return nil, errors.New("product name is empty")
	}
	if err := k.ensureReady(); err != nil {
		return nil, err
	}
	if ctx == nil {
		ctx = context.Background()
	}

	list, err := k.ks.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list namespaces for product %s: %w", productName, err)
	}
	namespaces := make([]string, 0)
	for _, namespace := range list.Items {
		if namespace.Name == productName || strings.HasPrefix(namespace.Name, productName+"--") {
			namespaces = append(namespaces, namespace.Name)
		}
	}
	sort.SliceStable(namespaces, func(i, j int) bool {
		if namespaces[i] == productName {
			return false
		}
		if namespaces[j] == productName {
			return true
		}
		return namespaces[i] < namespaces[j]
	})

	zero := int64(0)
	propagation := metav1.DeletePropagationForeground
	for _, namespace := range namespaces {
		err := k.ks.CoreV1().Namespaces().Delete(ctx, namespace, metav1.DeleteOptions{
			GracePeriodSeconds: &zero,
			PropagationPolicy:  &propagation,
		})
		if err != nil && !apierrors.IsNotFound(err) {
			return nil, fmt.Errorf("delete namespace %s: %w", namespace, err)
		}
	}
	for _, namespace := range namespaces {
		err := wait.PollUntilContextTimeout(ctx, time.Second, 5*time.Minute, true, func(ctx context.Context) (bool, error) {
			_, getErr := k.ks.CoreV1().Namespaces().Get(ctx, namespace, metav1.GetOptions{})
			if apierrors.IsNotFound(getErr) {
				return true, nil
			}
			return false, getErr
		})
		if err != nil {
			return nil, fmt.Errorf("wait for namespace %s deletion: %w", namespace, err)
		}
	}
	return namespaces, nil
}

// CheckNamespace 检查namespace是否存在
func (k *Client) CheckNamespace(namespace string) (bool, error) {
	if err := k.ensureReady(); err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(k.ctx, time.Duration(k.timeout)*time.Second)
	defer cancel()
	_, err := k.ks.CoreV1().Namespaces().Get(ctx, namespace, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return false, nil
		}
		k.log.Error("CheckNamespace error", zap.Error(err))
		return false, err
	}
	return true, nil
}

// EnsureNamespace creates a namespace when it does not exist. The bool result
// reports whether this call created it.
func (k *Client) EnsureNamespace(ctx context.Context, namespace string) (bool, error) {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" {
		return false, fmt.Errorf("namespace is empty")
	}
	if err := k.ensureReady(); err != nil {
		return false, err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if k.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(k.timeout)*time.Second)
		defer cancel()
	}

	_, err := k.ks.CoreV1().Namespaces().Get(ctx, namespace, metav1.GetOptions{})
	if err == nil {
		return false, nil
	}
	if !apierrors.IsNotFound(err) {
		return false, fmt.Errorf("get namespace %s: %w", namespace, err)
	}

	_, err = k.ks.CoreV1().Namespaces().Create(ctx, &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: namespace},
	}, metav1.CreateOptions{})
	if apierrors.IsAlreadyExists(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("create namespace %s: %w", namespace, err)
	}
	return true, nil
}
