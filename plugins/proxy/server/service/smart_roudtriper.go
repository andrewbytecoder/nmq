package service

import (
	"net/http"

	"golang.org/x/net/http/httpguts"
)

// newSmartRoundTripper 基于一个基础 Transport 创建智能 RoundTripper。
//
// 它克隆出三个不同协议配置的 Transport 实例，在转发请求时根据请求特征
// 自动选择最合适的协议传输层。
//
// 使用示例：
//
//	baseTransport := &http.Transport{
//	    TLSClientConfig: &tls.Config{...},
//	    IdleConnTimeout: 90 * time.Second,
//	}
//	smartRT := newSmartRoundTripper(baseTransport)
//	// 此后所有请求由 smartRT.RoundTrip 自动路由到合适的 Transport
func newSmartRoundTripper(transport *http.Transport) *smartRoundTripper {
	// ---------- Transport 1：纯 HTTP/1.1 ----------
	// 专用于 WebSocket、SPDY 等需要 Connection: Upgrade 的协议。
	// HTTP/2 不支持协议升级（Upgrade），因此这类请求必须走 HTTP/1.1。
	transportHTTP1 := transport.Clone()
	transportHTTP1.Protocols = new(http.Protocols)
	transportHTTP1.Protocols.SetHTTP1(true) // 只启用 HTTP/1.1，禁用 HTTP/2 和 H2C

	// ---------- Transport 2：HTTP/1.1 + HTTP/2 (ALPN 协商) ----------
	// 默认传输层，支持通过 TLS ALPN 自动协商 HTTP/1.1 或 HTTP/2。
	// 在 TLS 握手时，客户端和服务端协商最高可用的 HTTP 版本。
	// 现代 REST API 和 gRPC 请求通常走此路径。
	transportHTTP2 := transport.Clone()
	transportHTTP2.Protocols = new(http.Protocols)
	transportHTTP2.Protocols.SetHTTP1(true) // 启用 HTTP/1.1 作为回退
	transportHTTP2.Protocols.SetHTTP2(true) // 启用 HTTP/2 (通过 ALPN 协商)

	// ---------- Transport 3：H2C (HTTP/2 Cleartext) ----------
	// 用于非加密连接上直接使用 HTTP/2（无需 TLS，无需 ALPN 协商）。
	// 客户端在连接建立后直接发送 HTTP/2 的 connection preface (PRI * HTTP/2.0...)
	// 这是 "HTTP/2 with prior knowledge" 模式。
	// 典型场景：内部服务间通信，不需要 TLS 加密但需要 HTTP/2 的多路复用能力。
	transportH2C := transport.Clone()
	transportH2C.Protocols = new(http.Protocols)
	transportH2C.Protocols.SetUnencryptedHTTP2(true) // 非加密 HTTP/2，不设 HTTP1/HTTP2 flag

	return &smartRoundTripper{
		http2: transportHTTP2, // 默认：支持 H1/H2 自动协商
		http:  transportHTTP1, // 降级：纯 H1，用于 Upgrade
		h2c:   transportH2C,   // 特殊：非加密 H2
	}
}

// smartRoundTripper 智能路由三轮运输器。
//
// 根据请求的协议特征，自动选择最合适的 HTTP Transport：
//   - Connection: Upgrade → HTTP/1.1（WebSocket 等）
//   - URL scheme = "h2c" → H2C（非加密 HTTP/2）
//   - 其他 → HTTP/1.1 + HTTP/2 ALPN 协商
//
// 设计原因：HTTP/2 不支持 Connection Upgrade（RFC 7540 §8.1.2.2），
// 因此 WebSocket 等协议必须降级到 HTTP/1.1。
type smartRoundTripper struct {
	http2 *http.Transport // 默认 Transport：支持 H1 + H2 ALPN 自动协商
	http  *http.Transport // 纯 HTTP/1.1 Transport：用于 Connection: Upgrade 请求
	h2c   *http.Transport // H2C Transport：非加密 HTTP/2（prior knowledge）
}

// Clone 深拷贝当前 smartRoundTripper。
// 返回一个新的实例，内部的三个 Transport 也会被克隆，
// 确保多个 smartRoundTripper 之间互不影响。
func (m *smartRoundTripper) Clone() http.RoundTripper {
	return &smartRoundTripper{
		http:  m.http.Clone(),
		http2: m.http2.Clone(),
		h2c:   m.h2c.Clone(),
	}
}

// RoundTrip 实现 http.RoundTripper 接口，是请求转发的核心方法。
//
// 路由逻辑（按优先级）：
//  1. 检测 Connection: Upgrade → 强制走 HTTP/1.1（最高优先级）
//  2. 检测 h2c scheme → 走非加密 HTTP/2
//  3. 默认 → 走 H1/H2 ALPN 协商
//
// 使用示例：
//
//	// 场景 1：WebSocket 请求 → 自动走 HTTP/1.1
//	req, _ := http.NewRequest("GET", "wss://ws.example.com/chat", nil)
//	req.Header.Set("Connection", "Upgrade")
//	req.Header.Set("Upgrade", "websocket")
//	resp, _ := smartRT.RoundTrip(req) // → m.http.RoundTrip(req)
//
//	// 场景 2：H2C 内部服务调用 → 自动走非加密 HTTP/2
//	req, _ := http.NewRequest("POST", "h2c://internal:8080/api", body)
//	resp, _ := smartRT.RoundTrip(req) // → m.h2c.RoundTrip(req)
//
//	// 场景 3：普通 HTTPS 请求 → H1/H2 自动协商
//	req, _ := http.NewRequest("GET", "https://api.example.com/data", nil)
//	resp, _ := smartRT.RoundTrip(req) // → m.http2.RoundTrip(req)
func (m *smartRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	// -------- 判断 1：是否为 h2c 协议 --------
	// h2c 是 "HTTP/2 Cleartext" 的 scheme，表示不加密的 HTTP/2 连接。
	// 在转发前将 scheme 从 "h2c" 改为 "http"，因为底层 Go Transport
	// 不认识 "h2c" 协议，需要还原为标准 scheme 再发送。
	h2c := req.URL.Scheme == "h2c"
	// 判断：如果 scheme 是 "h2c"，则重写为 "http"。
	// 例如 "h2c://backend:8080/api" → "http://backend:8080/api"
	// 协议选择（H2C vs 普通 HTTP/1）会在后续判断中通过 m.h2c 处理，
	// 这里只需确保 URL scheme 合法。
	if h2c {
		req.URL.Scheme = "http"
	}

	// -------- 判断 2：是否为 Connection Upgrade 请求（最高优先级） --------
	// HTTP/2 规范（RFC 7540 §8.1.2.2）明确禁止 Connection-specific header fields，
	// 包括 Connection 和 Upgrade。因此 WebSocket、SPDY 等需要协议升级的请求
	// 必须使用 HTTP/1.1。
	//
	// HeaderValuesContainsToken 解析 Connection 头中的 token 列表，
	// 判断是否包含 "Upgrade"（大小写不敏感）。
	// 例如：
	//   Connection: Upgrade              → true
	//   Connection: keep-alive, Upgrade  → true
	//   Connection: keep-alive           → false
	//
	// 判断：如果 Connection 头包含 "Upgrade" token，则强制使用纯 HTTP/1.1 Transport，
	// 跳过后续所有判断（此分支优先级最高）。
	if httpguts.HeaderValuesContainsToken(req.Header["Connection"], "Upgrade") {
		return m.http.RoundTrip(req) // 纯 HTTP/1.1，禁用 HTTP/2
	}

	// -------- 判断 3：是否为 h2c 请求 --------
	// 已经排除 Connection Upgrade 的情况，此处判断是否为 h2c 请求。
	// h2c 模式不需要 TLS 握手，也不需要 Connection Upgrade，
	// 客户端直接发送 HTTP/2 connection preface 开始通信。
	//
	// 判断：如果原始 scheme 是 "h2c"（已在上面标记为 h2c=true），
	// 使用 H2C Transport。
	if h2c {
		return m.h2c.RoundTrip(req) // 非加密 HTTP/2
	}

	// -------- 分支 4：默认路径 ---------
	// 既不是 Connection Upgrade，也不是 h2c。
	// 使用支持 H1/H2 ALPN 协商的默认 Transport。
	// 对于 HTTPS 连接，TLS 握手时通过 ALPN 自动选择 HTTP/1.1 或 HTTP/2。
	// 对于普通 HTTP 连接，自动使用 HTTP/1.1。
	return m.http2.RoundTrip(req) // H1/H2 自动协商
}
