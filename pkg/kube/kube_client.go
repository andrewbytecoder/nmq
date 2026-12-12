package kube

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/andrewbytecoder/nmq/pkg/options"
	"github.com/andrewbytecoder/nmq/version"
	"go.uber.org/zap"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type Client struct {
	mu         sync.Mutex
	ctx        context.Context
	ks         kubernetes.Interface
	log        *zap.Logger
	timeout    int
	configFile string
	config     *rest.Config
	masterHost string
}

var ErrConfigurationUnavailable = errors.New("kubernetes configuration unavailable")

func SetCtxt(ctx context.Context) options.Option {
	return func(c interface{}) {
		c.(*Client).ctx = ctx
	}
}

func SetLogger(log *zap.Logger) options.Option {
	return func(c interface{}) {
		c.(*Client).log = log
	}
}

func SetTimeout(timeout int) options.Option {
	return func(c interface{}) {
		c.(*Client).timeout = timeout
	}
}

func SetKubeConfig(configFile string) options.Option {
	return func(c interface{}) {
		c.(*Client).configFile = configFile
	}
}

func SetMasterHost(masterHost string) options.Option {
	return func(c interface{}) {
		c.(*Client).masterHost = masterHost
	}
}

func NewKubeClient(opts ...options.Option) (*Client, error) {
	k := NewDeferredKubeClient(opts...)
	if err := k.Reload(); err != nil {
		return nil, err
	}
	return k, nil
}

// NewDeferredKubeClient creates a client whose kubeconfig is loaded on first use.
// It allows a first YsP installation to start before Kubernetes exists.
func NewDeferredKubeClient(opts ...options.Option) *Client {
	k := &Client{}
	for _, opt := range opts {
		opt(k)
	}
	return k
}

func (k *Client) Reload() error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.configFile != "" {
		if _, err := os.Stat(k.configFile); err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				return err
			}
			// 指定的 kubeconfig 不存在时，若平台默认 kubeconfig 存在（如安装脚本
			// 已在 ~/.kube/config 生成），不提前失败，回退到默认路径加载；
			// 否则保持"配置不可用"语义（首次安装前）
			if fallback, ferr := defaultKubeconfigPath(); ferr != nil || !kubeconfigFileExists(fallback) {
				return fmt.Errorf("%w: %v", ErrConfigurationUnavailable, err)
			}
		}
	}

	config, err := GetKubeConfigByPlatform(k.configFile, k.masterHost)
	if err != nil {
		if k.log != nil {
			k.log.Info("can not load kubeconfig", zap.Error(err))
		}
		return err
	}

	config.UserAgent = fmt.Sprintf(
		"%s/%s (%s/%s) ncp/%s",
		filepath.Base(os.Args[0]),
		version.Version,
		runtime.GOOS,
		runtime.GOARCH,
		version.GoVersion,
	)

	clientSet, err := kubernetes.NewForConfig(config)
	if err != nil {
		if k.log != nil {
			k.log.Error("can not create kubernetes client", zap.Error(err))
		}
		return err
	}

	k.ks = clientSet
	k.config = config

	return nil
}

// ReloadAndWait reloads kubeconfig until the resulting client can complete a
// TLS-authenticated discovery request. This is required after first-install
// scripts replace an old cluster and rotate its CA and client certificates.
func (k *Client) ReloadAndWait(ctx context.Context, timeout, interval time.Duration) error {
	if timeout <= 0 {
		timeout = 3 * time.Minute
	}
	if interval <= 0 {
		interval = 5 * time.Second
	}
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var lastErr error
	for {
		if err := k.Reload(); err != nil {
			lastErr = err
		} else {
			k.mu.Lock()
			clientSet := k.ks
			k.mu.Unlock()
			if clientSet != nil {
				if _, err := clientSet.Discovery().ServerVersion(); err == nil {
					return nil
				} else {
					lastErr = err
				}
			}
		}
		if k.log != nil {
			k.log.Warn("Kubernetes client is not ready after kubeconfig reload", zap.Error(lastErr))
		}
		select {
		case <-waitCtx.Done():
			return fmt.Errorf("reload Kubernetes client and verify API server: %w: %v", waitCtx.Err(), lastErr)
		case <-time.After(interval):
		}
	}
}

// PingServer 探测 Kubernetes API server 当前是否可用：
// 加载 kubeconfig 并完成一次版本探测，任一环节失败即视为集群不可用。
func (k *Client) PingServer(timeout time.Duration) error {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	if err := k.ensureReady(); err != nil {
		return err
	}
	config := k.restConfig()
	if config == nil {
		return ErrConfigurationUnavailable
	}
	// ServerVersion 不支持 ctx，超时由 rest.Config 的 Timeout 控制
	probeConfig := rest.CopyConfig(config)
	probeConfig.Timeout = timeout
	clientSet, err := kubernetes.NewForConfig(probeConfig)
	if err != nil {
		return err
	}
	if _, err := clientSet.Discovery().ServerVersion(); err != nil {
		return err
	}
	return nil
}

func (k *Client) restConfig() *rest.Config {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.config == nil {
		return nil
	}
	return rest.CopyConfig(k.config)
}

func (k *Client) ensureReady() error {
	k.mu.Lock()
	ready := k.ks != nil && k.config != nil
	k.mu.Unlock()
	if ready {
		return nil
	}
	return k.Reload()
}

// IsConfigurationUnavailable reports the expected pre-install states where no
// Kubernetes client can exist yet. Runtime API, authentication, and TLS errors
// are deliberately excluded so an installed but unhealthy cluster stays visible.
func IsConfigurationUnavailable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrConfigurationUnavailable) {
		return true
	}
	for current := err; current != nil; current = errors.Unwrap(current) {
		if clientcmd.IsEmptyConfig(current) {
			return true
		}
	}
	return false
}

func isContainerEnv() bool {
	fi, err := os.Stat("/var/run/secrets/kubernetes.io/serviceaccount/token")
	return os.Getenv("KUBERNETES_SERVICE_HOST") != "" &&
		os.Getenv("KUBERNETES_SERVICE_PORT") != "" &&
		err == nil && !fi.IsDir()
}

func getLinuxKubeconfig() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	defaultPath := filepath.Join(home, ".kube", "config")
	if _, err := os.Stat(defaultPath); err == nil {
		return defaultPath, nil
	}
	return os.Getenv("KUBECONFIG"), nil
}

func getWindowsKubeconfig() (string, error) {
	userProfile := os.Getenv("USERPROFILE")
	defaultPath := filepath.Join(userProfile, ".kube", "config")
	if _, err := os.Stat(defaultPath); err == nil {
		return defaultPath, nil
	}
	return os.Getenv("KUBECONFIG"), nil
}

// defaultKubeconfigPath 返回平台默认的 kubeconfig 路径（~/.kube/config 或 KUBECONFIG）
func defaultKubeconfigPath() (string, error) {
	switch runtime.GOOS {
	case "linux", "darwin":
		return getLinuxKubeconfig()
	case "windows":
		return getWindowsKubeconfig()
	default:
		return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

// kubeconfigFileExists 判断路径是否为一个可读的普通文件
func kubeconfigFileExists(path string) bool {
	if path == "" {
		return false
	}
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir()
}

func GetKubeConfigByPlatform(configFile string, host string) (*rest.Config, error) {
	var kubeconfig string
	var err error

	if configFile != "" {
		kubeconfig = filepath.Join(configFile)
		config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			// 指定 kubeconfig 缺失或无效（如首次安装后 WorkDir 下尚未生成，
			// 而安装脚本已把 kubeconfig 写入 ~/.kube/config），回退到平台默认路径
			if fallback, ferr := defaultKubeconfigPath(); ferr == nil && fallback != "" && fallback != kubeconfig {
				if cfg, err2 := clientcmd.BuildConfigFromFlags("", fallback); err2 == nil {
					// windows 下必须指定host才能访问 k8s api
					if runtime.GOOS == "windows" && host != "" {
						cfg.Host = buildMasterURL(host)
					}
					return cfg, nil
				}
			}
			return nil, err
		}
		// windows 下必须指定host才能访问 k8s api
		if runtime.GOOS == "windows" && host != "" {
			config.Host = buildMasterURL(host)
		}
		return config, nil
	}

	if isContainerEnv() {
		config, err := rest.InClusterConfig()
		if err != nil {
			return nil, err
		}
		return config, nil
	}

	masterURL := ""
	switch goos := runtime.GOOS; goos {
	case "linux", "darwin":
		kubeconfig, err = getLinuxKubeconfig()
		if err != nil {
			return nil, err
		}
	case "windows":
		masterURL = buildMasterURL(host)
		kubeconfig, err = getWindowsKubeconfig()
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unsupported OS: %s", goos)
	}

	return clientcmd.BuildConfigFromFlags(masterURL, kubeconfig)
}

func buildMasterURL(host string) string {
	kubeURL := url.URL{
		Scheme: "https",
		Host:   fmt.Sprintf("%s:6443", host),
	}
	return kubeURL.String()
}
