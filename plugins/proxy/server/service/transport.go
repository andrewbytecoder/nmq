package service

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/andrewbytecoder/nmq/internal/config/dynamic"
	"github.com/andrewbytecoder/nmq/pkg/types"
	nmqtls "github.com/andrewbytecoder/nmq/plugins/proxy/tls"
	"github.com/spiffe/go-spiffe/v2/bundle/x509bundle"
	"github.com/spiffe/go-spiffe/v2/spiffeid"
	"github.com/spiffe/go-spiffe/v2/spiffetls/tlsconfig"
	"github.com/spiffe/go-spiffe/v2/svid/x509svid"
	"go.uber.org/zap"
)

// SpiffeX509Source 是 SPIFFE X.509 SVID 源接口。
// 它组合了两个能力：
//   - x509svid.Source：提供自身 SVID（GetX509SVID），用于 mTLS 客户端证书
//   - x509bundle.Source：提供信任域 Bundle（GetX509BundleForTrustDomain），用于验证对端证书
//
// 使用示例：
//
//	source, _ := workloadapi.NewX509Source(ctx,
//	    workloadapi.WithClientOptions(workloadapi.WithAddr("unix:///run/spire/sockets/agent.sock")),
//	)
//	tm := NewTransportManger(source) // source 同时满足两个 Source 接口
type SpiffeX509Source interface {
	x509svid.Source
	x509bundle.Source
}

// TransportManager HTTP 传输层管理器。
//
// 负责管理 HTTP 反向代理到后端服务时使用的 http.RoundTripper 和 tls.Config。
// 当动态配置更新时，按照最小变更原则增量更新：
//   - 旧配置中仍存在的项 → 对比差异，有变化才重建
//   - 旧配置中被删除的项 → 清理
//   - 新配置中新增的项 → 创建
//
// 每个 RoundTripper 关联一个 TLS 配置，支持三种 TLS 模式：
//  1. SPIFFE mTLS：通过 Workload API 获取身份证书
//  2. 传统 TLS/mTLS：自定义 CA、客户端证书、cipher suite 等
//  3. 无 TLS：纯 HTTP 直连
//
// 使用示例：
//
//	cfg := map[string]*dynamic.ServersTransport{
//	    "my-api@internal": {
//	        ServerName: "api.example.com",
//	        RootCAs:    []types.FileOrContent{"ca-cert.pem"},
//	    },
//	}
//	tm.Update(cfg)                                    // 更新配置
//	rt, err := tm.GetRoundTripper("my-api@internal")  // 获取对应的 RoundTripper
//	resp, _ := rt.RoundTrip(req)
type TransportManager struct {
	log *zap.Logger // 日志记录器

	rtLock        sync.RWMutex                         // 读写锁，保护以下三个 map 的并发访问
	roundTrippers map[string]http.RoundTripper         // 按名称索引的 RoundTripper 实例
	configs       map[string]*dynamic.ServersTransport // 当前活跃的 transport 配置（用于增量 diff）
	tlsConfigs    map[string]*tls.Config               // 按名称索引的 TLS 配置

	spiffeXSource SpiffeX509Source // SPIFFE 身份源，nil 表示未启用 SPIFFE
}

// NewTransportManger 创建传输管理器实例。
// spiffeXSource 可以为 nil（不使用 SPIFFE 的场景）。
func NewTransportManger(log *zap.Logger, spiffeXSource SpiffeX509Source) *TransportManager {
	return &TransportManager{
		roundTrippers: make(map[string]http.RoundTripper),
		configs:       make(map[string]*dynamic.ServersTransport),
		tlsConfigs:    make(map[string]*tls.Config),
		spiffeXSource: spiffeXSource,
	}
}

// Update 增量更新所有 ServersTransport 配置。
//
// 两阶段 diff 算法：
//
//	阶段一：遍历旧配置 → 删除不存在的项，更新有变化的项
//	阶段二：遍历新配置 → 创建新增的项
//
// 使用示例：
//
//	// 首次更新：创建两个 transport
//	tm.Update(map[string]*dynamic.ServersTransport{
//	    "api@internal": {ServerName: "api.example.com"},
//	    "db@internal":  {InsecureSkipVerify: true},
//	})
//
//	// 二次更新："api@internal" 配置不变→跳过重建；删除 "db@internal"；新增 "cache@internal"
//	tm.Update(map[string]*dynamic.ServersTransport{
//	    "api@internal":   {ServerName: "api.example.com"},    // 不变，跳过
//	    "cache@internal": {ServerName: "cache.example.com"},   // 新增
//	})
func (t *TransportManager) Update(newConfigs map[string]*dynamic.ServersTransport) {
	t.rtLock.Lock()
	defer t.rtLock.Unlock()

	// ========== 阶段一：遍历旧配置，处理变更和删除 ==========
	for configName, config := range t.configs {
		newConfig, ok := newConfigs[configName]
		// 判断 1：旧配置中的项是否在新配置中已不存在。
		// ok == false → 该 transport 被删除，需要清理所有关联资源。
		if !ok {
			delete(t.configs, configName)
			delete(t.roundTrippers, configName)
			delete(t.tlsConfigs, configName)
			continue // 跳过此配置，继续处理下一个
		}

		// 判断 2：新配置与旧配置是否完全一致。
		// reflect.DeepEqual 对两个配置做深度比较，完全相同则无需重建 RoundTripper。
		// 这避免了不必要的 TLS 握手状态丢失和连接池重建。
		// 例如：配置热加载时，未变化的 transport 不受影响。
		if reflect.DeepEqual(newConfig, config) {
			continue // 配置未变化，跳过重建
		}

		// 配置有变化，重新构建 TLS 配置和 RoundTripper
		var (
			err       error
			tlsConfig *tls.Config
		)

		// 判断 3：是否成功创建了 TLS 配置。
		// 失败原因可能是：SPIFFE 与传统 TLS 同时配置、无效 cipher suite、
		// 非法 TLS 版本等。失败时记录错误并跳过该配置。
		if tlsConfig, err = t.createTLSConfig(newConfig); err != nil {
			t.log.Error("failed to create tls config", zap.Error(err))
			continue // 跳过该配置，不更新 RoundTripper
		}
		t.tlsConfigs[configName] = tlsConfig

		// 创建新的 RoundTripper
		t.roundTrippers[configName], err = t.createRoundTripper(newConfig, tlsConfig)
		// 判断 4：RoundTripper 创建是否失败。
		// 失败时不致命——降级使用 http.DefaultTransport 保证服务可用。
		// 这比直接让请求失败更合理。
		if err != nil {
			t.log.Error("failed to create round tripper", zap.Error(err))
			t.roundTrippers[configName] = http.DefaultTransport // 降级兜底
		}
	}

	// ========== 阶段二：遍历新配置，创建新增的项 ==========
	for newConfigName, newConfig := range newConfigs {
		// 判断 5：新配置是否已经存在于旧配置中。
		// 阶段一已经处理过已有的项（更新或跳过），
		// 此处只处理真正新增的项，避免重复创建。
		if _, ok := t.configs[newConfigName]; ok {
			continue // 已存在（阶段一已处理），跳过
		}

		var (
			err       error
			tlsConfig *tls.Config
		)

		// 判断 6：是否成功创建了 TLS 配置（新增项）。
		if tlsConfig, err = t.createTLSConfig(newConfig); err != nil {
			t.log.Error("failed to create tls config", zap.Error(err))
			continue
		}
		t.tlsConfigs[newConfigName] = tlsConfig

		// 创建新的 RoundTripper
		t.roundTrippers[newConfigName], err = t.createRoundTripper(newConfig, tlsConfig)
		// 判断 7：RoundTripper 创建是否失败（新增项）。
		// 同样降级使用 http.DefaultTransport。
		if err != nil {
			t.log.Error("failed to create round tripper", zap.Error(err))
			t.roundTrippers[newConfigName] = http.DefaultTransport
		}
	}

	// 替换为新配置（用于下次 diff）
	t.configs = newConfigs
}

// GetRoundTripper 根据 transport 名称获取对应的 RoundTripper。
//
// 名称规则：
//   - 空字符串 → 自动替换为 "default@internal"（内置默认 transport）
//   - "name@provider" → 精确匹配（来自动态配置中的 serversTransports 定义）
//
// 使用示例：
//
//	// 获取默认 transport
//	rt, _ := tm.GetRoundTripper("")
//
//	// 获取特定 transport
//	rt, _ := tm.GetRoundTripper("my-api@file")
//	resp, _ := rt.RoundTrip(req)
func (t *TransportManager) GetRoundTripper(name string) (http.RoundTripper, error) {
	// 判断 1：name 是否为空。
	// 空名称表示未指定 transport，使用内置默认值 "default@internal"。
	// 所有 service 至少有一个默认 transport 可用。
	if len(name) == 0 {
		name = "default@internal"
	}

	t.rtLock.RLock()
	defer t.rtLock.RUnlock()

	// 判断 2：指定名称的 RoundTripper 是否存在。
	if rt, ok := t.roundTrippers[name]; ok {
		return rt, nil
	}

	return nil, fmt.Errorf("round tripper not found for name: %s", name)
}

// Get 根据 transport 名称获取原始 ServersTransport 配置。
//
// 使用示例：
//
//	cfg, _ := tm.Get("my-api@file")
//	fmt.Printf("ServerName: %s\n", cfg.ServerName)
func (t *TransportManager) Get(name string) (*dynamic.ServersTransport, error) {
	// 判断：name 为空 → 使用默认值 "default@internal"
	if len(name) == 0 {
		name = "default@internal"
	}

	t.rtLock.RLock()
	defer t.rtLock.RUnlock()

	// 判断：配置是否存在
	if rt, ok := t.configs[name]; ok {
		return rt, nil
	}

	return nil, fmt.Errorf("transport not found for name: %s", name)
}

// GetTLSConfig 根据 transport 名称获取对应的 tls.Config。
//
// 使用示例：
//
//	tlsCfg, _ := tm.GetTLSConfig("my-api@file")
func (t *TransportManager) GetTLSConfig(name string) (*tls.Config, error) {
	// 判断：name 为空 → 使用默认值 "default@internal"
	if len(name) == 0 {
		name = "default@internal"
	}

	t.rtLock.RLock()
	defer t.rtLock.RUnlock()

	// 判断：TLS 配置是否存在
	if rt, ok := t.tlsConfigs[name]; ok {
		return rt, nil
	}

	return nil, fmt.Errorf("tls config not found for name: %s", name)
}

// createTLSConfig 根据 ServersTransport 配置构建 tls.Config。
//
// 两种 TLS 模式（互斥）：
//   - SPIFFE mTLS：通过 Workload API 自动获取证书和 Bundle
//   - 传统 TLS：自定义 RootCA、客户端证书、cipher suites、TLS 版本等
//
// 两者不能同时配置，否则返回错误。
//
// 使用示例：
//
//	// SPIFFE mTLS 配置
//	cfg := &dynamic.ServersTransport{
//	    Spiffe: &dynamic.Spiffe{
//	        IDs: []string{"spiffe://example.org/api"},
//	    },
//	}
//	tlsCfg, _ := tm.createTLSConfig(cfg)
//
//	// 传统 mTLS 配置
//	cfg := &dynamic.ServersTransport{
//	    ServerName:   "api.example.com",
//	    RootCAs:      []types.FileOrContent{"/etc/certs/ca.pem"},
//	    Certificates: types.Certificates{...}, // 客户端证书
//	    CipherSuites: []string{"TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384"},
//	    MinVersion:   "VersionTLS13",
//	}
//	tlsCfg, _ := tm.createTLSConfig(cfg)
func (t *TransportManager) createTLSConfig(cfg *dynamic.ServersTransport) (*tls.Config, error) {
	var config *tls.Config

	// ========== 分支 A：SPIFFE mTLS ==========
	// 判断 1：是否配置了 SPIFFE 身份认证。
	// cfg.Spiffe 非 nil 表示该 transport 需要使用 SPIFFE 进行 mTLS。
	if cfg.Spiffe != nil {
		// 判断 2：全局 SPIFFE Source 是否已初始化。
		// 如果在 transport 中启用了 SPIFFE，但 nmq 启动时未配置
		// spiffe.workloadAPIAddr（spiffeXSource 为 nil），
		// 则无法获取自身身份证书，必须报错。
		if t.spiffeXSource == nil {
			return nil, errors.New("spiffe is enabled for this transport but bot configured")
		}

		// 构建 SPIFFE 身份验证器，决定哪些对端 SPIFFE ID 被信任
		spiffeAuthorizer, err := buildSpiffeAuthorizer(cfg.Spiffe)
		// 判断 3：验证器是否构建成功。
		// 失败原因：SPIFFE ID 格式非法、trustDomain 格式非法等。
		if err != nil {
			return nil, fmt.Errorf("failed to build spiffe authorizer: %w", err)
		}

		// 构建 SPIFFE mTLS 客户端配置：
		//   - 第一个 spiffeXSource：自身 SVID（客户端证书）
		//   - 第二个 spiffeXSource：信任域 Bundle（验证对端证书）
		//   - authorizer：身份验证器（白名单/信任域/任意）
		config = tlsconfig.MTLSClientConfig(t.spiffeXSource, t.spiffeXSource, spiffeAuthorizer)
	}

	// ========== 分支 B：传统 TLS ==========
	// 判断 4：是否配置了任何传统 TLS 字段。
	// 这些字段任一非零值即表示用户想使用传统 TLS：
	//   - InsecureSkipVerify：跳过证书验证（测试用）
	//   - RootCAs：自定义 CA 证书池
	//   - ServerName：TLS SNI 服务器名称
	//   - Certificates：客户端证书（mTLS）
	//   - PeerCertURI：对端证书 URI SAN 校验（已废弃）
	//   - PeerCertSANs：对端证书 SAN 校验
	//   - CipherSuites：TLS 1.2 及以下密码套件
	//   - MaxVersion/MinVersion：TLS 协议版本范围
	if cfg.InsecureSkipVerify || len(cfg.RootCAs) > 0 || len(cfg.ServerName) > 0 || len(cfg.Certificates) > 0 || cfg.PeerCertURI != "" || len(cfg.PeerCertSANs) > 0 || len(cfg.CipherSuites) > 0 || cfg.MaxVersion != "" || cfg.MinVersion != "" {
		// 判断 5：冲突检测——是否同时配置了 SPIFFE 和传统 TLS。
		// SPIFFE 分支（分支 A）已经设置了 config，此时又检测到传统 TLS 字段，
		// 说明用户同时配置了两种互斥的认证方式，必须报错。
		if config != nil {
			return nil, errors.New("TlS and SPIFFE configuration cannot be defined at the same time")
		}

		// --- 解析 CipherSuites ---
		// crypto/tls 对 CipherSuites 的处理：
		//   - nil：使用 Go 默认密码套件
		//   - 空非 nil slice：不提供任何 TLS 1.0-1.2 密码（仅 TLS 1.3 可用）
		// 因此必须保持 nil 直到至少有一个合法 cipher 被追加。
		// 非法 cipher 直接报错拒绝，防止配置错误导致密码策略被静默削弱。
		var cipherSuites []uint16
		for _, cipher := range cfg.CipherSuites {
			cipherID, exists := nmqtls.CipherSuites[cipher]
			// 判断 6：cipher suite 名称是否在已知列表中。
			// 不在列表中说明配置错误（拼写错误或使用了不支持的套件），
			// 直接返回错误而不是静默跳过。
			// 例如：配置了 "TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384" → 查表得 ID → 追加
			//       配置了 "INVALID_CIPHER" → 报错
			if !exists {
				return nil, fmt.Errorf("invalid cipher suite: %s", cipher)
			}
			cipherSuites = append(cipherSuites, cipherID)
		}

		// --- 解析 MinVersion ---
		var minVersion uint16
		// 判断 7：是否指定了 TLS 最低版本。
		// 例如：MinVersion: "VersionTLS13" → 只允许 TLS 1.3
		if cfg.MinVersion != "" {
			value, exists := nmqtls.MinVersion[cfg.MinVersion]
			// 判断 8：版本名称是否合法。
			if !exists {
				return nil, fmt.Errorf("invalid min version: %s", cfg.MinVersion)
			}
			minVersion = value
		}

		// --- 解析 MaxVersion ---
		var maxVersion uint16
		// 判断 9：是否指定了 TLS 最高版本。
		// 例如：MaxVersion: "VersionTLS13" → 最高支持 TLS 1.3
		if cfg.MaxVersion != "" {
			value, exists := nmqtls.MaxVersion[cfg.MaxVersion]
			// 判断 10：版本名称是否合法。
			if !exists {
				return nil, fmt.Errorf("invalid TLS maximum version: %s", cfg.MaxVersion)
			}
			maxVersion = value
		}

		// 判断 11：最小版本是否大于最大版本。
		// 例如：MinVersion="VersionTLS13", MaxVersion="VersionTLS12" → 矛盾，报错
		if minVersion > maxVersion {
			return nil, fmt.Errorf("TLS minimum version %s is above the maximum version %s", cfg.MinVersion, cfg.MaxVersion)
		}

		// 构建传统 TLS 配置
		config = &tls.Config{
			ServerName:         cfg.ServerName,
			InsecureSkipVerify: cfg.InsecureSkipVerify,
			RootCAs:            createRootCACertPool(cfg.RootCAs),
			Certificates:       cfg.Certificates.GetCertificates(),
			CipherSuites:       cipherSuites,
			MinVersion:         minVersion,
			MaxVersion:         maxVersion,
		}

		// --- 对端证书 SAN 校验 ---
		// 从 PeerCertSANs 复制一份，避免修改原始配置数据
		peeerCertSANs := make([]nmqtls.SAN, len(cfg.PeerCertSANs))
		copy(peeerCertSANs, cfg.PeerCertSANs)

		// 判断 12：是否配置了已废弃的 PeerCertURI。
		// PeerCertURI 已被 PeerCertSANs 取代，这里做向后兼容。
		// 如果设置了 PeerCertURI，将其包装为 URI 型 SAN 追加到列表。
		if cfg.PeerCertURI != "" {
			t.log.Warn("PeerCertURI option is deprecated, please use PeerCertSANs instead")
			peeerCertSANs = append(peeerCertSANs, nmqtls.SAN{
				Type:  nmqtls.SANURIType,
				Value: cfg.PeerCertURI,
			})
		}

		// 判断 13：是否有需要校验的对端证书 SAN。
		// 只有当 SAN 列表非空时才设置自定义 VerifyPeerCertificate 回调。
		// 该回调在标准 Go TLS 证书链验证完成后额外执行，
		// 检查对端证书的 SAN 字段是否匹配配置中指定的值。
		// 例如：PeerCertSANs: [{Type: "DNS", Value: "*.example.com"}]
		//       → 只接受证书 SAN 包含 *.example.com 的服务器
		if len(peeerCertSANs) > 0 {
			config.VerifyPeerCertificate = func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
				return nmqtls.VerifyPeerCertificate(peeerCertSANs, config.RootCAs, rawCerts)
			}
		}
	}

	// 如果两个分支都没进入（cfg.TLS 未配置任何字段），config 仍然是 nil。
	// 返回 config（可能为 nil，表示不需要 TLS）
	return config, nil
}

// connWithTimeouts 在标准 net.Conn 之上包装了每次读写的超时控制。
//
// 与设置一次性的 SetDeadline 不同，这种包装在每次 Read/Write 之前动态重设
// 超时时间，并在操作完成后清除 deadline，避免影响后续非超时操作。
//
// 使用场景：HTTP 请求的逐次读/写超时，而非连接级别的全局超时。
type connWithTimeouts struct {
	net.Conn // 嵌入标准连接，继承所有方法

	readTimeout  time.Duration // 每次 Read 操作的超时时间
	writeTimeout time.Duration // 每次 Write 操作的超时时间
}

// Read 在每次读取前重设读 deadline。
//
// 流程：
//  1. 设置读超时 = 当前时间 + readTimeout
//  2. 执行实际读取
//  3. defer 清除读 deadline（避免影响后续操作）
//
// 使用示例：
//
//	// 配置：每次读 30 秒超时，每次写 10 秒超时
//	conn := &connWithTimeouts{
//	    Conn:         rawTCPConn,
//	    readTimeout:  30 * time.Second,
//	    writeTimeout: 10 * time.Second,
//	}
//	buf := make([]byte, 4096)
//	n, _ := conn.Read(buf) // 自动设置 30s 读超时
func (c connWithTimeouts) Read(b []byte) (n int, err error) {
	// 判断：是否配置了读超时。
	// readTimeout > 0 时才设置 deadline，为 0 表示无限等待。
	if c.readTimeout > 0 {
		// 设置读 deadline = 当前时间 + readTimeout
		// SetReadDeadline 会在超时后导致 Read 返回 timeout error
		_ = c.SetReadDeadline(time.Now().Add(c.readTimeout))
		// defer 清除 deadline：将 deadline 设为零值 time.Time{} 即可清除
		defer c.SetReadDeadline(time.Time{})
	}

	n, err = c.Conn.Read(b)
	// 判断：Read 是否失败。
	// 失败直接返回，不做额外处理（超时错误会在调用方被捕获）。
	if err != nil {
		return n, err
	}
	return n, err
}

// Write 在每次写入前重设写 deadline。
func (c connWithTimeouts) Write(b []byte) (n int, err error) {
	// 判断：是否配置了写超时。
	// writeTimeout > 0 时才设置 deadline。
	if c.writeTimeout > 0 {
		_ = c.SetWriteDeadline(time.Now().Add(c.writeTimeout))
		defer c.SetWriteDeadline(time.Time{})
	}
	n, err = c.Conn.Write(b)
	// 判断：Write 是否失败。
	if err != nil {
		return n, err
	}
	return n, err
}

// customDialContext 创建自定义的 DialContext 函数，在连接建立后包装读写超时。
//
// 如果配置了 ReadTimeout 或 WriteTimeout，返回的连接会被包装为 connWithTimeouts，
// 每次读/写自动设置超时。如果没有配置超时，返回原始连接以减少包装开销。
//
// 使用示例：
//
//	// 配置 30s 读超时、10s 写超时
//	cfg := &dynamic.ForwardingTimeouts{
//	    ReadTimeout:  types.Duration(30 * time.Second),
//	    WriteTimeout: types.Duration(10 * time.Second),
//	}
//	dialer := &net.Dialer{Timeout: 5 * time.Second}
//	dialCtx := customDialContext(dialer, cfg)
//	conn, _ := dialCtx(ctx, "tcp", "backend:8080")
//	// conn 每次 Read 自动设置 30s 超时，Write 自动设置 10s 超时
func customDialContext(d *net.Dialer, cfg *dynamic.ForwardingTimeouts) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		conn, err := d.DialContext(ctx, network, addr)

		// 判断：是否两个超时都为 0 或负数（不配置超时）。
		// 无需超时控制时直接返回原始连接，避免 connWithTimeouts 包装的开销。
		if cfg.ReadTimeout <= 0 && cfg.WriteTimeout <= 0 {
			return conn, err
		}

		// 包装连接，每次读写自动设置超时
		custom := &connWithTimeouts{
			Conn:         conn,
			readTimeout:  time.Duration(cfg.ReadTimeout),
			writeTimeout: time.Duration(cfg.WriteTimeout),
		}

		return custom, err
	}
}

// createRoundTripper 根据 ServersTransport 配置创建 http.RoundTripper。
//
// 三层包装结构：
//
//	┌─────────────────────────────────────┐
//	│  kerberosRoundTripper                │  ← NTLM/Kerberos 连接黏滞
//	│  ┌─────────────────────────────────┐ │
//	│  │  smartRoundTripper / Transport   │ │  ← HTTP/1、HTTP/2、H2C 智能选择
//	│  │  ┌─────────────────────────────┐ │ │
//	│  │  │  http.Transport              │ │ │  ← 底层连接池、TLS、超时
//	│  │  └─────────────────────────────┘ │ │
//	│  └─────────────────────────────────┘ │
//	└─────────────────────────────────────┘
//
// 使用示例：
//
//	cfg := &dynamic.ServersTransport{
//	    MaxIdleConnsPerHost: 200,
//	    ForwardingTimeouts: &dynamic.ForwardingTimeouts{
//	        DialTimeout:            types.Duration(5 * time.Second),
//	        ResponseHeaderTimeout:  types.Duration(30 * time.Second),
//	    },
//	    DisableHTTP2: false,
//	}
//	tlsCfg := &tls.Config{ServerName: "backend.example.com"}
//	rt, _ := tm.createRoundTripper(cfg, tlsCfg)
func (t *TransportManager) createRoundTripper(cfg *dynamic.ServersTransport, tlsConfig *tls.Config) (http.RoundTripper, error) {
	// 判断 1：配置是否为 nil。
	// 防御性检查，避免后续操作 panic。
	if cfg == nil {
		return nil, errors.New("no transport configuration given")
	}

	// 底层 TCP 拨号器，默认 30s 超时
	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	// 判断 2：是否配置了 ForwardingTimeouts。
	// 如果配置了，用自定义拨号超时覆盖默认的 30s。
	if cfg.ForwardingTimeouts != nil {
		dialer.Timeout = time.Duration(cfg.ForwardingTimeouts.DialTimeout)
	}

	// 构建底层 http.Transport
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment, // 遵循环境变量 HTTP_PROXY
		DialContext:           dialer.DialContext,        // 默认拨号函数
		MaxIdleConnsPerHost:   cfg.MaxIdleConnsPerHost,   // 每个 host 最大空闲连接数
		IdleConnTimeout:       90 * time.Second,          // 空闲连接保活时间
		TLSHandshakeTimeout:   10 * time.Second,          // TLS 握手超时
		ExpectContinueTimeout: 1 * time.Second,           // 100-continue 超时
		TLSClientConfig:       tlsConfig,                 // TLS 配置（可能为 nil）
		ReadBufferSize:        64 * 1024,                 // 64KB 读缓冲区
		WriteBufferSize:       64 * 1024,                 // 64KB 写缓冲区
	}

	// 判断 3：是否配置了 ForwardingTimeouts（第二次使用）。
	// 除了 DialTimeout 之外，还有更多超时参数可在此配置。
	if cfg.ForwardingTimeouts != nil {
		transport.ResponseHeaderTimeout = time.Duration(cfg.ForwardingTimeouts.ResponseHeaderTimeout)
		transport.IdleConnTimeout = time.Duration(cfg.ForwardingTimeouts.IdleConnTimeout)
		// 替换为自定义 DialContext（带读写超时包装）
		transport.DialContext = customDialContext(dialer, cfg.ForwardingTimeouts)

		// 配置 HTTP/2 健康检查参数：
		//   - SendPingTimeout（原 ReadIdleTimeout）：连接空闲多久后发送 ping 检测存活
		//   - PingTimeout：ping 的响应等待超时
		// Go 1.24 之前这些参数在 golang.org/x/net/http2 中，现移至 net/http.HTTP2Config。
		// 此处仅配置健康检查参数，不控制 HTTP/2 协议是否启用。
		transport.HTTP2 = &http.HTTP2Config{
			SendPingTimeout: time.Duration(cfg.ForwardingTimeouts.ReadIdleTimeout),
			PingTimeout:     time.Duration(cfg.ForwardingTimeouts.PingTimeout),
		}
	}

	// 判断 4：是否禁用了 HTTP/2。
	// DisableHTTP2 为 true 时直接返回纯 http.Transport（仅 HTTP/1.1），
	// 并用 kerberosRoundTripper 包装以支持 NTLM/Kerberos 连接黏滞。
	// 例如：后端是 IIS + Windows 集成认证，需要禁用 HTTP/2 多路复用。
	if cfg.DisableHTTP2 {
		return &kerberosRoundTripper{
			OriginalRoundTripper: transport,
			new: func() http.RoundTripper {
				return transport.Clone() // 克隆独立的 Transport 用于连接黏滞
			},
		}, nil
	}

	// HTTP/2 启用时，使用 smartRoundTripper 实现 H1/H2/H2C 智能路由
	rt := newSmartRoundTripper(transport)
	return &kerberosRoundTripper{
		OriginalRoundTripper: rt,
		new:                  func() http.RoundTripper { return rt.Clone() },
	}, nil
}

// stickyRoundTripper 用于在 HTTP 请求的 context 中标记"需要连接黏滞"。
//
// 当后端要求 NTLM 或 Kerberos (Negotiate) 认证时，认证过程需要多轮握手，
// 且握手状态绑定在特定 TCP 连接上。因此后续请求必须"黏滞"在同一条连接，
// 不能使用 HTTP/2 多路复用或连接池的其他连接。
//
// RoundTripper 字段：
//   - nil：尚未检测到需要黏滞的认证方式，走原始 RoundTripper
//   - 非 nil：该 RoundTripper 被专门分配给当前请求链，后续请求复用
type stickyRoundTripper struct {
	RoundTripper http.RoundTripper
}

// transportKeyType 是 context key 的专用类型，避免与其他包的 key 冲突。
// 使用未导出类型确保只有本包可以设置和读取此 key。
type transportKeyType string

// transportKey 是存储在 context 中的连接黏滞标记 key。
var transportKey = transportKeyType("transport")

// AddTransportOnContext 在 context 中注入 stickyRoundTripper 标记。
//
// 使用示例：
//
//	// 在中间件或路由层标记该请求可能需要连接黏滞
//	ctx = AddTransportOnContext(ctx)
//	req = req.WithContext(ctx)
//	// 后续 kerberosRoundTripper.RoundTrip 会检查该标记
func AddTransportOnContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, transportKey, &stickyRoundTripper{})
}

// kerberosRoundTripper 实现连接黏滞的 NTLM/Kerberos 认证 RoundTripper。
//
// 工作原理：
//  1. 首次请求 → 使用 OriginalRoundTripper
//  2. 检查响应头 WWW-Authenticate 是否包含 NTLM 或 Negotiate
//  3. 如果是 → 克隆一个新的独立 Transport（new()），后续请求黏滞在此 Transport 上
//  4. 后续请求 → 直接使用黏滞的 Transport（同一 TCP 连接）
//
// 为什么需要连接黏滞：
// NTLM 和 Kerberos (Negotiate) 认证是连接级别的——握手状态（challenge-response）
// 绑定在具体的 TCP 连接上。HTTP/2 多路复用和连接池会打乱连接映射，导致认证失败。
type kerberosRoundTripper struct {
	// new 创建新的 RoundTripper 实例（通常是 Transport.Clone()）。
	// 用于在检测到 NTLM/Negotiate 认证后创建"专属"连接。
	new func() http.RoundTripper

	// OriginalRoundTripper 默认的 RoundTripper，在所有非黏滞请求上使用。
	OriginalRoundTripper http.RoundTripper
}

// RoundTrip 实现 http.RoundTripper，支持 NTLM/Kerberos 连接黏滞。
//
// 决策流程：
//
//	请求进入
//	  │
//	  ├─ context 中有 stickyRoundTripper？
//	  │    │
//	  │    ├─ 没有 → 走默认 RoundTripper（不参与黏滞逻辑）
//	  │    │
//	  │    └─ 有 ─→ stickyRoundTripper.RoundTripper 不为 nil？
//	  │              │
//	  │              ├─ 已有 → 已经黏滞，直接使用
//	  │              │
//	  │              └─ nil ─→ 首次请求，走原始 RoundTripper
//	  │                         │
//	  │                         └─ 响应头含 NTLM/Negotiate？
//	  │                              │
//	  │                              ├─ 是 → 创建新 Transport，赋值到 stickyRoundTripper
//	  │                              └─ 否 → 正常返回，下次请求重复此流程
//
// 使用示例：
//
//	// YAML 配置中的后端可能使用 NTLM 认证
//	// serversTransport 自动被 kerberosRoundTripper 包装
//	// 用户无需感知，认证过程透明
func (k *kerberosRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	// 判断 1：context 中是否有 stickyRoundTripper 标记。
	// 类型断言从 context 中提取 stickyRoundTripper：
	//   - ok == true：标记存在，可能需要进行连接黏滞
	//   - ok == false：标记不存在，该请求不参与黏滞逻辑，走默认路径
	value, ok := request.Context().Value(transportKey).(*stickyRoundTripper)
	if !ok {
		return k.OriginalRoundTripper.RoundTrip(request)
	}

	// 判断 2：是否已经创建了黏滞的 RoundTripper。
	// value.RoundTripper 不为 nil 表示此前已检测到 NTLM/Negotiate，
	// 并已为此请求链创建了专属 Transport。
	// 后续请求直接使用这个黏滞的 Transport，保证同一 TCP 连接。
	if value.RoundTripper != nil {
		return value.RoundTripper.RoundTrip(request)
	}

	// 首次请求：走原始 RoundTripper
	resp, err := k.OriginalRoundTripper.RoundTrip(request)

	// 判断 3：响应头是否包含 NTLM 或 Negotiate 认证。
	// 检查条件：
	//   - err == nil：请求成功（没有网络错误）
	//   - WWW-Authenticate 响应头包含 "NTLM" 或 "Negotiate" 前缀
	//
	// 如果满足，说明后端需要连接级认证，创建专属 Transport 并赋值给 stickyRoundTripper。
	// 此后所有使用同一 context 链的请求都会在判断 2 中直接走黏滞路径。
	//
	// 例如：后端返回 WWW-Authenticate: Negotiate → 检测到 → 创建专属 Transport
	//       后端返回 WWW-Authenticate: Bearer → 不匹配 → 不创建黏滞 Transport
	if err == nil && containsNTLMorNegotiate(resp.Header.Values("WWW-Authenticate")) {
		value.RoundTripper = k.new() // 克隆新的独立 Transport
	}

	return resp, err
}

// containsNTLMorNegotiate 检查 HTTP 头值列表中是否包含 NTLM 或 Negotiate 认证方案。
//
// 使用 slices.ContainsFunc 对每个头值做前缀匹配：
//   - "NTLM" 开头 → Windows NTLM 认证
//   - "Negotiate" 开头 → Kerberos/SPNEGO 认证
//
// 示例：
//
//	headers := []string{"Negotiate", "NTLM"}
//	containsNTLMorNegotiate(headers) // → true
//
//	headers := []string{"Bearer realm=\"example\""}
//	containsNTLMorNegotiate(headers) // → false
func containsNTLMorNegotiate(h []string) bool {
	return slices.ContainsFunc(h, func(s string) bool {
		// 判断：字符串是否以 "NTLM" 或 "Negotiate" 开头。
		// HasPrefix 大小写敏感，符合 HTTP 认证方案的标准写法。
		return strings.HasPrefix(s, "NTLM") || strings.HasPrefix(s, "Negotiate")
	})
}

// createRootCACertPool 从配置中的文件或内容读取 CA 证书，构建 x509.CertPool。
//
// 参数 rootCAs 为空时返回 nil，表示不自定义 CA 池，使用系统默认 CA。
// 读取失败的证书会被静默跳过（continue），只加载成功解析的证书。
//
// 使用示例：
//
//	rootCAs := []types.FileOrContent{"/etc/ssl/ca.pem", "-----BEGIN CERTIFICATE-----\n...\n-----END CERTIFICATE-----"}
//	pool := createRootCACertPool(rootCAs)
//	// pool 包含两个 CA 证书，用于验证后端自签名证书
func createRootCACertPool(rootCAs []types.FileOrContent) *x509.CertPool {
	// 判断：CA 列表是否为空。
	// 空列表表示不需要自定义根证书池，返回 nil。
	if len(rootCAs) == 0 {
		return nil
	}
	roots := x509.NewCertPool()

	for _, cert := range rootCAs {
		certContent, err := cert.Read()
		// 判断：读取 CA 证书内容是否失败。
		// 失败时静默跳过该证书，继续处理下一个。
		// 原因：单个文件不可读不应中断所有证书的加载。
		if err != nil {
			continue
		}
		roots.AppendCertsFromPEM(certContent)
	}

	return roots
}

// buildSpiffeAuthorizer 根据 SPIFFE 配置构建对端身份验证器。
//
// 三种认证模式（按优先级从高到低）：
//  1. IDs 白名单：只允许列表中精确的 SPIFFE ID — 最严格
//  2. TrustDomain 信任域：允许指定域下所有 SPIFFE ID — 中等
//  3. default 兜底：接受任何 SPIFFE 身份 — 最宽松，不验证
//
// 使用示例：
//
//	// 模式 1：白名单
//	cfg := &dynamic.Spiffe{IDs: []string{"spiffe://example.org/api", "spiffe://example.org/web"}}
//	auth, _ := buildSpiffeAuthorizer(cfg) // → AuthorizeOneOf(...)
//
//	// 模式 2：信任域
//	cfg := &dynamic.Spiffe{TrustDomain: "example.org"}
//	auth, _ := buildSpiffeAuthorizer(cfg) // → AuthorizeMemberOf(...)
//
//	// 模式 3：不验证
//	cfg := &dynamic.Spiffe{}
//	auth, _ := buildSpiffeAuthorizer(cfg) // → AuthorizeAny()
func buildSpiffeAuthorizer(cfg *dynamic.Spiffe) (tlsconfig.Authorizer, error) {
	switch {
	// 判断 1：是否配置了白名单 SPIFFE ID 列表。
	// IDs 非空时使用 AuthorizeOneOf，后端 SPIFFE ID 必须精确匹配列表中的某个值。
	// 例如 ids: ["spiffe://example.org/db"] → 只接受 spiffe://example.org/db
	case len(cfg.IDs) > 0:
		spiffeIDs := make([]spiffeid.ID, 0, len(cfg.IDs))
		for _, rawID := range cfg.IDs {
			id, err := spiffeid.FromString(rawID)
			// 判断 2：单个 SPIFFE ID 格式是否合法。
			// 非法格式（非 spiffe:// 前缀、空字符串等）直接报错。
			if err != nil {
				return nil, fmt.Errorf("parsing SPIFFE ID: %w", err)
			}
			spiffeIDs = append(spiffeIDs, id)
		}
		return tlsconfig.AuthorizeOneOf(spiffeIDs...), nil

	// 判断 3：是否配置了信任域。
	// TrustDomain 非空时使用 AuthorizeMemberOf，允许该域下任意 SPIFFE ID。
	// 例如 trustDomain: "example.org" → 允许 spiffe://example.org/ 下的所有服务
	case cfg.TrustDomain != "":
		td, err := spiffeid.TrustDomainFromString(cfg.TrustDomain)
		// 判断 4：信任域格式是否合法。
		if err != nil {
			return nil, fmt.Errorf("parsing trust domain: %w", err)
		}
		return tlsconfig.AuthorizeMemberOf(td), nil

	// 判断 5：既无白名单也无信任域。
	// 使用 AuthorizeAny，不做 SPIFFE 身份校验，接受任何身份甚至无 SPIFFE 证书。
	// 安全级别最低，等价于只验证 TLS 证书链。
	default:
		return tlsconfig.AuthorizeAny(), nil
	}
}
