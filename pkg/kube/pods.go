package kube

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"go.uber.org/zap"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/kubernetes"
)

func (k *Client) DeletePods(ctx context.Context, namespace string, podNames []string) map[string]bool {
	result := make(map[string]bool, len(podNames))
	if err := k.ensureReady(); err != nil {
		for _, name := range podNames {
			result[name] = false
		}
		return result
	}
	if ctx == nil {
		ctx = context.Background()
	}
	zero := int64(0)
	for _, name := range podNames {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		err := k.ks.CoreV1().Pods(namespace).Delete(ctx, name, metav1.DeleteOptions{GracePeriodSeconds: &zero})
		result[name] = err == nil
		if err != nil && k.log != nil {
			k.log.Warn("delete pod for restart failed", zap.String("namespace", namespace), zap.String("pod", name), zap.Error(err))
		}
	}
	return result
}

func (k *Client) WaitForPodPrefixReady(ctx context.Context, namespace, prefix string) error {
	if err := k.ensureReady(); err != nil {
		return err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return fmt.Errorf("pod prefix is empty")
	}
	err := wait.PollUntilContextCancel(ctx, 2*time.Second, true, func(ctx context.Context) (bool, error) {
		pods, err := k.ks.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
		if err != nil {
			if k.log != nil {
				k.log.Warn("wait for pod ready: list pods failed", zap.String("namespace", namespace), zap.Error(err))
			}
			return false, nil
		}
		matched := false
		for _, pod := range pods.Items {
			if !strings.HasPrefix(pod.Name, prefix) {
				continue
			}
			matched = true
			if pod.Status.Phase != corev1.PodRunning || len(pod.Status.ContainerStatuses) == 0 {
				return false, nil
			}
			for _, status := range pod.Status.ContainerStatuses {
				if !status.Ready {
					return false, nil
				}
			}
		}
		return matched, nil
	})
	if err == nil {
		return nil
	}
	diagnosticCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	detail, diagnosticErr := k.podPrefixDiagnostics(diagnosticCtx, namespace, prefix)
	if diagnosticErr != nil {
		return fmt.Errorf("%w; collect pod diagnostics: %v", err, diagnosticErr)
	}
	if detail != "" {
		return fmt.Errorf("%w; %s", err, detail)
	}
	return err
}

func (k *Client) podPrefixDiagnostics(ctx context.Context, namespace, prefix string) (string, error) {
	pods, err := k.ks.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", err
	}
	parts := make([]string, 0)
	matchedNames := make(map[string]struct{})
	for _, pod := range pods.Items {
		if !strings.HasPrefix(pod.Name, prefix) {
			continue
		}
		matchedNames[pod.Name] = struct{}{}
		statusParts := []string{fmt.Sprintf("pod %s phase=%s", pod.Name, pod.Status.Phase)}
		for _, condition := range pod.Status.Conditions {
			if condition.Status == corev1.ConditionFalse && strings.TrimSpace(condition.Message) != "" {
				statusParts = append(statusParts, fmt.Sprintf("%s=%s: %s", condition.Type, condition.Reason, condition.Message))
			}
		}
		statuses := append(append([]corev1.ContainerStatus(nil), pod.Status.InitContainerStatuses...), pod.Status.ContainerStatuses...)
		for _, status := range statuses {
			switch {
			case status.State.Waiting != nil:
				statusParts = append(statusParts, fmt.Sprintf("container %s waiting=%s: %s", status.Name,
					status.State.Waiting.Reason, status.State.Waiting.Message))
			case status.State.Terminated != nil:
				statusParts = append(statusParts, fmt.Sprintf("container %s terminated=%s exitCode=%d: %s", status.Name,
					status.State.Terminated.Reason, status.State.Terminated.ExitCode, status.State.Terminated.Message))
			case !status.Ready:
				statusParts = append(statusParts, fmt.Sprintf("container %s is not ready (restarts=%d)", status.Name, status.RestartCount))
			}
		}
		parts = append(parts, strings.Join(statusParts, ", "))
	}
	if len(matchedNames) == 0 {
		return fmt.Sprintf("no pods matched prefix %s in namespace %s", prefix, namespace), nil
	}
	events, err := k.ks.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{
		FieldSelector: fields.OneTermEqualSelector("type", corev1.EventTypeWarning).String(),
	})
	if err == nil {
		sort.SliceStable(events.Items, func(i, j int) bool {
			return events.Items[i].LastTimestamp.Time.After(events.Items[j].LastTimestamp.Time)
		})
		count := 0
		for _, event := range events.Items {
			if _, ok := matchedNames[event.InvolvedObject.Name]; !ok {
				continue
			}
			parts = append(parts, fmt.Sprintf("event %s/%s: %s", event.InvolvedObject.Name, event.Reason, event.Message))
			count++
			if count == 5 {
				break
			}
		}
	}
	detail := strings.Join(parts, "; ")
	const maxDiagnosticLength = 4096
	if len(detail) > maxDiagnosticLength {
		detail = detail[:maxDiagnosticLength] + "...(truncated)"
	}
	return detail, nil
}

// GetPodListByNamespace 根据命名空间获取 Pod 信息
// 参数 namespace 指定要查询的命名空间
// 返回值为 *corev1.PodList 和 error，其中 PodList 包含了该命名空间下的所有 Pod 信息
func (k *Client) GetPodListByNamespace(namespace string) (*corev1.PodList, error) {
	if err := k.ensureReady(); err != nil {
		return nil, err
	}
	// 创建一个具有超时控制的上下文
	ctx, cancel := context.WithTimeout(k.ctx, time.Duration(k.timeout)*time.Second)
	defer cancel() // 函数结束时取消上下文

	// 调用 Kubernetes API 获取指定命名空间下的所有 Pod 列表
	listItem, err := k.ks.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		// 记录错误日志并返回错误
		k.log.Error("GetPodListByNamespace error", zap.Error(err))
		return nil, err
	}

	return listItem, nil
}

// GetPodListByLabel 根据标签选择器获取所有命名空间下的 Pod 信息
// 参数 labelSelector 是用于筛选 Pod 的标签选择器字符串
// 返回值为 *corev1.PodList 和 error，其中 PodList 包含了匹配标签的所有 Pod 信息
func (k *Client) GetPodListByLabel(labelSelector string) (*corev1.PodList, error) {
	if err := k.ensureReady(); err != nil {
		return nil, err
	}
	// 创建一个具有超时控制的上下文
	ctx, cancel := context.WithTimeout(k.ctx, time.Duration(k.timeout)*time.Second)
	defer cancel() // 函数结束时取消上下文

	// 调用 Kubernetes API 获取所有命名空间下匹配标签选择器的 Pod 列表
	return k.ks.CoreV1().Pods(metav1.NamespaceAll).List(ctx, metav1.ListOptions{
		LabelSelector: labelSelector,
	})
}

type Workload struct {
	Namespace string
	Name      string
}

func getDeploymentPods(
	ctx context.Context,
	client kubernetes.Interface,
	dep *appsv1.Deployment,
) (*corev1.PodList, error) {

	selector := labels.SelectorFromSet(dep.Spec.Selector.MatchLabels).String()

	// 1. 找到属于该 Deployment 的 RS
	rsList, err := client.AppsV1().ReplicaSets(dep.Namespace).List(ctx, metav1.ListOptions{
		LabelSelector: selector,
	})
	if err != nil {
		return nil, err
	}

	rsUIDs := make(map[string]struct{})
	for _, rs := range rsList.Items {
		for _, owner := range rs.OwnerReferences {
			if owner.Kind == "Deployment" && owner.Name == dep.Name {
				rsUIDs[string(rs.UID)] = struct{}{}
			}
		}
	}

	if len(rsUIDs) == 0 {
		return &corev1.PodList{}, nil
	}

	// 2. List Pod
	podList, err := client.CoreV1().Pods(dep.Namespace).List(ctx, metav1.ListOptions{
		LabelSelector: selector,
	})
	if err != nil {
		return nil, err
	}

	// 3. 过滤 ownerReferences
	filtered := make([]corev1.Pod, 0, len(podList.Items))
	for _, pod := range podList.Items {
		for _, owner := range pod.OwnerReferences {
			if owner.Kind == "ReplicaSet" {
				if _, ok := rsUIDs[string(owner.UID)]; ok {
					filtered = append(filtered, pod)
				}
			}
		}
	}

	podList.Items = filtered
	return podList, nil
}

func getStatefulSetPods(
	ctx context.Context,
	client kubernetes.Interface,
	sts *appsv1.StatefulSet,
) (*corev1.PodList, error) {

	selector := labels.SelectorFromSet(sts.Spec.Selector.MatchLabels).String()
	return client.CoreV1().Pods(sts.Namespace).List(ctx, metav1.ListOptions{
		LabelSelector: selector,
	})
}

func getDaemonSetPods(
	ctx context.Context,
	client kubernetes.Interface,
	ds *appsv1.DaemonSet,
) (*corev1.PodList, error) {

	selector := labels.SelectorFromSet(ds.Spec.Selector.MatchLabels).String()
	return client.CoreV1().Pods(ds.Namespace).List(ctx, metav1.ListOptions{
		LabelSelector: selector,
	})
}

func (k *Client) GetPodListByWorkload(workloads Workload) (*corev1.PodList, error) {
	if err := k.ensureReady(); err != nil {
		return nil, err
	}
	// 创建一个具有超时控制的上下文
	ctx, cancel := context.WithTimeout(k.ctx, time.Duration(k.timeout)*time.Second)
	defer cancel() // 函数结束时取消上下文
	ns, name := workloads.Namespace, workloads.Name

	// 1. 先试 Deployment
	if dep, err := k.ks.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{}); err == nil {
		return getDeploymentPods(ctx, k.ks, dep)
	}

	// 2. 再试 StatefulSet
	if sts, err := k.ks.AppsV1().StatefulSets(ns).Get(ctx, name, metav1.GetOptions{}); err == nil {
		return getStatefulSetPods(ctx, k.ks, sts)
	}

	// 3. 再试 DaemonSet
	if ds, err := k.ks.AppsV1().DaemonSets(ns).Get(ctx, name, metav1.GetOptions{}); err == nil {
		return getDaemonSetPods(ctx, k.ks, ds)
	}

	return nil, fmt.Errorf("workload %s/%s not found as Deployment/DaemonSet/StatefulSet", ns, name)
}
