// Package hrw 实现了 Highest Random Weight (HRW)，即 Rendezvous Hashing 一致性哈希负载均衡算法。
//
// 算法原理：
// HRW (Rendezvous Hashing / 最高随机权重哈希) 是一种分布式哈希算法，
// 前身为 "Browser-based Thundering Herd" 问题解决器，目前已广泛用于负载均衡。
//
// 核心公式：对每个候选后端 backend[i]，计算：
//
//	score[i] = weight[i] * (1 / -ln(hash(clientKey + backend[i].name)))
//
// 其中 hash 映射到 (0, 1) 浮点区间，-ln(x) 将均匀分布转变为偏态分布，
// 使得每个 client 的后端得分具有显著区分度。最终选择 score 最高的后端。
//
// 请求处理流程（ServeHTTP）：
//
//	    客户端请求到来
//	          │
//	┌─────────┴─────────┐
//	│   提取客户端 key    │
//	│ strategy.GetIP()   │
//	│ 或 nginxUpstreamHashBy │
//	└─────────┬─────────┘
//	          │
//	┌─────────┴─────────┐
//	│  nextServer(key)   │
//	│                    │
//	│ 1.过滤 healthy     │
//	│ 2.排除 fenced      │
//	│ 3.逐个计算 score    │
//	│ 4.选最高分 ← HRW  │
//	└─────────┬─────────┘
//	          │
//	┌─────────┴─────────┐
//	│   err != nil ?     │
//	│   Y: 503/500      │
//	│   N: 转发到后端    │
//	└────────────────────┘
//
// 一致性保证（Same-Key-Same-Backend）：
//
//	假设有 3 个后端 srv-a (weight=2), srv-b (weight=1), srv-c (weight=3)
//	client IP = 10.0.0.5 → key = "10.0.0.5"
//	score["10.0.0.5" + "srv-a"] = 2 * 1/(-ln(hash)) ≈ 0.43
//	score["10.0.0.5" + "srv-b"] = 1 * 1/(-ln(hash)) ≈ 0.15
//	score["10.0.0.5" + "srv-c"] = 3 * 1/(-ln(hash)) ≈ 0.31
//	→ 选中 srv-a，只要 srv-a 存活，10.0.0.5 始终路由到 srv-a
//
// 后端扩缩容影响最小：
//
//	新增 srv-d 时，只有 hash(key+"srv-d") 最高的那些 key 会被迁移，其余 key 不受影响
//	移出 srv-a 时，只有原本命中 srv-a 的 key 需要重新分配到其他后端
//
// YAML 配置示例：
//
//	http:
//	  services:
//	    my-hrw-service:
//	      loadBalancer:
//	        servers:
//	          - url: "http://backend1:8080"
//	            weight: 2
//	          - url: "http://backend2:8080"
//	            weight: 1
//	          - url: "http://backend3:8080"
//	            weight: 3
//	      healthCheck:
//	        path: "/healthz"
//	        interval: "10s"
package hrw

import (
	"context"
	"errors"
	"hash/fnv"
	"math"
	"net/http"
	"sync"

	"github.com/andrewbytecoder/nmq/internal/config/dynamic"
	"github.com/andrewbytecoder/nmq/plugins/proxy/ingressnginx"
	"github.com/andrewbytecoder/nmq/plugins/proxy/ip"
	"go.uber.org/zap"
)

// errNoAvailableServer 表示当前没有可用（健康且未被 fencing）的后端服务器。
//
// 当所有后端都被标记为 DOWN 或 fenced 时返回此错误，
// 调用方（ServeHTTP）会将此错误映射为 HTTP 503 Service Unavailable。
var errNoAvailableServer = errors.New("no available server")

// namedHandler 包装一个 http.Handler，并附带后端名称和权重。
//
// 名称用于 HRW 哈希计算——客户端 key 与 name 拼接后参与哈希，
// 因此 name 必须全局唯一（通常使用后端的 URL 或服务名）。
//
// 权重用于调整 score 基数：weight 越高，该后端被选中的概率越大。
// 权重不影响一致性（同一 key 始终同一后端，但后端间的 key 分布受权重影响）。
//
// 使用示例：
//
//	h := &namedHandler{
//	    Handler: backendA,
//	    name:    "http://10.0.0.1:8080",
//	    weight:  2.0, // 相对于默认 weight=1 的后端，有大约 2 倍的 key 分布
//	}
type namedHandler struct {
	http.Handler

	// name 后端唯一标识，通常为 URL 或服务名称
	name string
	// weight 权重，影响 score 计算中的倍数因子
	weight float64
}

// Balancer 是基于 HRW（Rendezvous Hashing）的负载均衡器。
//
// 相比传统哈希环（如 Ketama），HRW 的优势：
//   - 无需维护虚拟节点
//   - 后端增删只影响最少量的 key 重分配
//   - 天然支持加权选择
//   - 算法简单，无环状结构维护开销
//
// 线程安全：handlersMu 保护 handlers/status/fenced 三个字段的并发读写。
//
// SetStatus → updaters 状态传播链（与 failover/mirror 中的模式一致）：
//
//	健康检查探测到后端 UP/DOWN
//	    │
//	    ▼
//	SetStatus(childName, up)
//	    │
//	    ▼
//	upBefore vs upAfter 是否变化？
//	    │
//	    ├── 不变 → 跳过通知（避免无意义抖动）
//	    │
//	    └── 变化 → 遍历 updaters，逐个调用 fn(upAfter)
//	                  │
//	                  ▼
//	              父层（如 sticky/failover）感知状态变化
//
// 使用示例（在路由构建时创建）：
//
//	lb := hrw.New(logger, true, "$http_x_user_id")
//	lb.AddServer("backend-1", handler1, dynamic.Server{Weight: intPtr(2)})
//	lb.AddServer("backend-2", handler2, dynamic.Server{Weight: intPtr(1)})
//	// 注册到父层以传播健康状态
//	lb.RegisterStatusUpdater(func(up bool) { parentLB.SetStatus(ctx, "hrw-group", up) })
type Balancer struct {
	log              *zap.Logger
	wantsHealthCheck bool

	// strategy 用于从 HTTP 请求中提取客户端标识（默认提取 RemoteAddr IP）。
	// 提取的 IP 作为 HRW 哈希的 clientKey。
	strategy ip.RemoteAddrStrategy
	// nginxUpstreamHashBy 支持 nginx 风格的自定义哈希变量，
	// 例如 "$http_x_user_id" 或 "$cookie_SESSION"。
	// 当非空时，将覆盖 strategy.GetIP() 提取的 key。
	// 空字符串表示不使用自定义变量，直接使用客户端 IP。
	nginxUpstreamHashBy string

	// handlersMu 保护 handlers 切片、status map 和 fenced map 的并发访问。
	// 使用 RWMutex 是因为读取（ServeHTTP 路径）远多于写入（配置变更时）。
	handlersMu sync.RWMutex
	// handlers 存储所有已注册的后端处理器，按 Add 调用顺序排列。
	// 同时用于：1) 遍历候选后端 2) 按 name 查找后端。
	handlers []*namedHandler
	// status 记录各子后端的健康状态，key 为后端 name。
	// 存在 → 健康（UP）；不存在 → 不健康（DOWN）。
	// 后端通过 Add 添加时默认写入 status（假设初始健康），
	// 后续通过 SetStatus 方法动态增删。
	//
	// 使用示例：
	//   status["http://10.0.0.1:8080"] = struct{}{}  // UP
	//   status 中不包含 "http://10.0.0.2:8080"       // DOWN
	status map[string]struct{}
	// updaters 是状态变化回调列表，当 Balancer 整体状态发生变化时触发。
	// 例如：从"至少有一个 UP"变为"全部 DOWN"，或反之。
	// 无需 mutex 保护——仅配置构建阶段修改，运行时只读。
	updaters []func(bool)
	// fenced 记录正在优雅退出（draining）但仍在服务的后端。
	// fenced 后端仍然健康（仍在 status 中），但在 nextServer 选后端时会被排除。
	// 这允许后端完成当前连接后再下线，避免直接摘除导致的连接中断。
	//
	// 使用场景：
	//   - K8s Pod 收到 SIGTERM → 标记为 fenced → 新请求不再路由到该 Pod
	//   - 已有连接继续处理直到完成 → Pod 最终退出
	fenced map[string]struct{}
}

// New 创建一个新的 HRW 负载均衡器实例。
//
// 参数：
//   - log: zap logger，用于记录 HRW 选后端、状态变更等日志
//   - wantHealthCheck: 是否启用健康检查。若为 false，RegisterStatusUpdater 会拒绝注册
//   - nginxUpstreamHashBy: nginx 风格的自定义哈希变量，如 "$http_x_user_id"。
//     空字符串表示仅使用客户端 IP 作为哈希 key。
//
// 使用示例：
//
//	// 场景1：基于客户端 IP 的一致性哈希
//	lb := hrw.New(logger, true, "")
//
//	// 场景2：基于自定义请求头的会话保持
//	lb := hrw.New(logger, true, "$http_x_session_id")
//	// 此时所有携带相同 X-Session-Id 头的请求都会路由到同一后端
func New(log *zap.Logger, wantHealthCheck bool, nginxUpstreamHashBy string) *Balancer {
	balancer := &Balancer{
		log:                 log,
		status:              make(map[string]struct{}),
		fenced:              make(map[string]struct{}),
		wantsHealthCheck:    wantHealthCheck,
		strategy:            ip.RemoteAddrStrategy{},
		nginxUpstreamHashBy: nginxUpstreamHashBy,
	}

	return balancer
}

// getNodeScore 计算客户端源地址 src 与后端 handler 之间的 HRW score。
//
// 算法步骤：
//  1. 将 src + handler.name 拼接后做 FNV-64a 哈希，得到 64 位无符号整数
//  2. 归一化到 (0, 1) 区间：score = hash / 2^64
//  3. 对 score 取 -ln 再取倒数：logScore = 1 / -ln(score)
//     这一步将 (0,1) 的均匀分布映射到 (0, +∞) 的偏态分布，
//     使得不同后端的得分差异足够大，避免碰撞
//  4. 乘以权重：final_score = logScore * weight
//
// 关于 -ln 变换的意义：
//
//	假设 hash 结果为 0.01 vs 0.02：
//	  -ln(0.01) ≈ 4.605,  1/4.605 ≈ 0.217
//	  -ln(0.02) ≈ 3.912,  1/3.912 ≈ 0.256
//	差异 ≈ 18%——即使 hash 值接近，score 也有足够区分度
//
//	对比直接使用 hash 值 (0.01 vs 0.02 仅差 1 倍)，-ln 变换增强了区分度。
//
// 使用示例：
//
//	// client IP = 10.0.0.5, backend name = "srv-a", weight = 2
//	score := getNodeScore(srvA, "10.0.0.5")
//	// hash("10.0.0.5srv-a") → 0x3A2F... → score = 0.43
func getNodeScore(handler *namedHandler, src string) float64 {
	h := fnv.New64a()
	h.Write([]byte(src + handler.name))
	sum := h.Sum64()
	// 归一化到 (0, 1)，使用全 2^64 做分母
	score := float64(sum) / math.Pow(2, 64)
	// 1 / -ln(score) 产生偏态分布，增强后端间的得分区分度
	logScore := 1.0 / -math.Log(score)

	// 最终得分 = 基数 score × 权重
	return logScore * handler.weight
}

// SetStatus 设置指定子后端的健康状态，并根据状态变化决定是否传播通知。
//
// 它是健康检查探针与负载均衡器之间的桥梁：
//   - 健康检查周期探测后端 /healthz
//   - 探测结果 → 调用 SetStatus(name, true/false)
//   - SetStatus 更新 status map
//   - 如果 Balancer 整体状态（"有UP" vs "全DOWN"）发生变化 → 触发所有 updaters
//
// 状态变化判断逻辑（决策树）：
//
//	upBefore = (len(status) > 0)   ← 当前是否有任何后端 UP?
//	更新 status map                 ← 插入或删除 childName
//	upAfter  = (len(status) > 0)   ← 更新后是否有任何后端 UP?
//
//	upBefore == upAfter ?
//	    │
//	    ├── true (无变化) → 跳过通知
//	    │   └── 示例：已有 srv-a UP，现在 srv-b 也变 UP
//	    │       upBefore=true, upAfter=true → 不传播
//	    │   └── 示例：原本全 DOWN，srv-a 变 DOWN 仍然是全 DOWN
//	    │       upBefore=false, upAfter=false → 不传播
//	    │
//	    └── false (有变化) → 调用所有 updaters
//	        ├── upAfter=true:  从全 DOWN → 至少一个 UP（恢复服务）
//	        │   示例：唯一后端 srv-a 从 DOWN 恢复为 UP
//	        │   → 父层 failover 感知到 UP，切回主 handler
//	        └── upAfter=false: 从至少一个 UP → 全 DOWN（服务降级）
//	            示例：最后一个健康后端 srv-a 变 DOWN
//	            → 父层 failover 感知到 DOWN，切换到 fallback handler
//
// 使用示例（健康检查回调中调用）：
//
//	// health checker goroutine
//	resp, err := http.Get("http://backend:8080/healthz")
//	if err != nil || resp.StatusCode != 200 {
//	    balancer.SetStatus(ctx, "http://backend:8080", false) // DOWN
//	} else {
//	    balancer.SetStatus(ctx, "http://backend:8080", true)  // UP
//	}
func (b *Balancer) SetStatus(ctx context.Context, childName string, up bool) {
	b.handlersMu.Lock()
	defer b.handlersMu.Unlock()

	// 记录状态变更前的 Balancer 整体状态：当前是否至少有一个 UP 的后端
	upBefore := len(b.status) > 0

	status := "DOWN"
	if up {
		// [if] child 被标记为 UP，记录日志状态为 "UP"
		status = "UP"
	}

	b.log.Info("Setting staus ", zap.String("childName", childName), zap.String("status", status))

	if up {
		// [if] child 健康：将 childName 加入 status map，表示该后端可用
		// 示例：srv-a 恢复健康 → status["srv-a"] = struct{}{}
		b.status[childName] = struct{}{}
	} else {
		// [if 的 else] child 不健康：从 status map 中删除 childName
		// 示例：srv-a 探活失败 → delete(status, "srv-a")
		// 注意：即使该后端不在 status 中，delete 也不报错（幂等操作）
		delete(b.status, childName)
	}

	// 记录状态变更后的 Balancer 整体状态
	upAfter := len(b.status) > 0
	status = "DOWN"
	if upAfter {
		// [if] 更新后至少有一个 UP，设置日志状态为 "UP"
		status = "UP"
	}

	// No Status Change
	if upBefore == upAfter {
		// [if] Balancer 整体状态未发生变化，无需传播通知给父层
		// 两种子情况：
		//
		// 情况1：之前至少一个 UP，现在仍至少一个 UP
		//   示例：srv-a UP, srv-b DOWN → srv-b 恢复为 UP
		//   状态：upBefore=true, upAfter=true → 不变，跳过通知
		//
		// 情况2：之前全 DOWN，现在仍全 DOWN
		//   示例：唯一后端 srv-a DOWN → srv-a 仍然是 DOWN（探测再次失败）
		//   状态：upBefore=false, upAfter=false → 不变，跳过通知
		if upAfter {
			// [if] 子情况：仍处于 UP 状态
			// 示例：3 个后端，其中 1 个 UP 2 个 DOWN，
			// 其中一个 DOWN 变为 UP → 整体仍 UP，无需通知父层
			b.log.Debug("Still UP, no need to propagate", zap.String("childName", childName))
		} else {
			// [if 的 else] 子情况：仍处于全 DOWN 状态
			// 示例：所有 3 个后端都已 DOWN，又一个后端探测失败报告 DOWN
			// → 整体仍全 DOWN，无需重复通知父层
			b.log.Debug("Still DOWN, no need to propagate", zap.String("childName", childName))
		}
		return
	}

	// Status Change: Balancer 整体状态发生了变化
	// 两种可能：
	//   upAfter == true:  从全 DOWN → 至少一个 UP（服务恢复）
	//   upAfter == false: 从至少一个 UP → 全 DOWN（服务完全不可用）
	if upAfter {
		// [if] 从全 DOWN 恢复为至少一个 UP
		// 示例：唯一后端 srv-a 从 DOWN 恢复 → 父层 failover 感知到 UP
		// → failover 将流量切回主 handler，停止使用 fallback
		b.log.Info("Propagating new UP status", zap.String("childName", childName))
	} else {
		// [if 的 else] 从至少一个 UP 变为全 DOWN
		// 示例：最后一个健康后端 srv-a 变 DOWN → 父层 failover 感知到 DOWN
		// → failover 将流量切换到 fallback handler
		b.log.Info("Propagating new DOWN status", zap.String("childName", childName))
	}
	// 遍历所有注册的状态变更回调，通知父层
	// 示例：updaters = [failover.onStatusChange, mirror.onStatusChange]
	//   → 两个父层组件同时感知到 HRW 组的健康状态变化
	for _, fn := range b.updaters {
		fn(upAfter)
	}
}

// RegisterStatusUpdater 注册一个状态变更回调函数。
//
// 当 Balancer 整体状态（"至少一个 UP" vs "全 DOWN"）发生变化时，
// 所有注册的回调函数都会被调用，传入当前的 up 状态。
//
// 典型用途：将 HRW 组的健康状态向上传播到父层组件，
// 如 failover、mirror、sticky 等负载均衡包装层。
//
// 线程不安全：此方法仅在配置构建阶段调用，此时尚无并发请求。
//
// 使用示例：
//
//	// 在路由初始化时注册
//	lb := hrw.New(logger, true, "")
//	err := lb.RegisterStatusUpdater(func(up bool) {
//	    parentFailover.SetHandlerStatus(ctx, "hrw-group", up)
//	})
//	if err != nil {
//	    // healthCheck 未启用
//	    log.Fatal("cannot register status updater without health check")
//	}
func (b *Balancer) RegisterStatusUpdater(fn func(up bool)) error {
	if !b.wantsHealthCheck {
		// [if] 未启用健康检查时拒绝注册 updater
		// 原因：没有健康检查就不会有 SetStatus 调用，
		// 注册的 updater 永远不会被触发，属于配置错误。
		//
		// 示例：YAML 配置中未声明 healthCheck 块，
		// 却在代码中尝试 lb.RegisterStatusUpdater(...)
		// → 返回此错误，提醒用户在配置中启用 healthCheck
		return errors.New("healthCheck not enabled in config for this HRW service")
	}
	b.updaters = append(b.updaters, fn)

	return nil
}

// ServeHTTP 处理 HTTP 请求，使用 HRW 算法将请求路由到一致性哈希选中的后端。
//
// 请求路由流程：
//  1. 从请求中提取客户端标识 key（默认 RemoteAddr IP）
//  2. 如果配置了 nginxUpstreamHashBy，使用自定义变量覆盖 key
//  3. 调用 nextServer(key) 选出得分最高的健康后端
//  4. 如果无可用后端 → 503；如果后端存在 → 直接转发
//
// 一致性保证示例：
//
//	client A (IP 10.0.0.1) 请求 /api/users：
//	  key = "10.0.0.1"
//	  nextServer("10.0.0.1") → srv-2 (得分最高)
//
//	client A 再次请求 /api/orders：
//	  key = "10.0.0.1"  (不变)
//	  nextServer("10.0.0.1") → srv-2 (同一后端！)
//
//	即使后端列表发生变化（新增 srv-4），只要 srv-2 仍然健康：
//	  nextServer("10.0.0.1") → srv-2 (不变，一致性保证)
func (b *Balancer) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// 从 HTTP 请求中提取客户端标识 key
	// strategy.GetIP 默认提取 req.RemoteAddr 中的 IP 地址
	// 示例：req.RemoteAddr = "10.0.0.5:54321" → key = "10.0.0.5"
	key := b.strategy.GetIP(req)

	b.log.Info("ServeHTTP()", zap.String("clientIP", key))

	// For supporting consistent hashing using custom variables or text
	if b.nginxUpstreamHashBy != "" {
		// [if] 配置了 nginx 风格的自定义哈希变量，替换默认 IP key
		// 这允许基于请求头、Cookie 或其他 nginx 变量做会话保持。
		//
		// ReplaceVariables 会解析 nginxUpstreamHashBy 中的变量引用，
		// 如 "$http_x_user_id" → 提取 req.Header["X-User-Id"] 的值
		//
		// 使用示例：
		//   nginxUpstreamHashBy = "$http_x_session_id"
		//   请求头 X-Session-Id: abc123
		//   → key = "abc123"
		//   所有携带 X-Session-Id: abc123 的请求都路由到同一后端
		//
		//   nginxUpstreamHashBy = "$cookie_SESSION"
		//   Cookie: SESSION=xyz789
		//   → key = "xyz789"
		//
		//   对比：不设置此字段时 key 仅为客户端 IP，
		//   同一 NAT 后的多个客户端会路由到同一后端。
		key = ingressnginx.ReplaceVariables(b.log, b.nginxUpstreamHashBy, req, nil, nil)
	}

	// 使用 HRW 算法选出得分最高的健康后端
	server, err := b.nextServer(key)
	if err != nil {
		// [if] nextServer 返回错误
		// 两种错误类型：
		//
		// 1. errNoAvailableServer → 所有后端都是 DOWN 或 fenced
		//    返回 HTTP 503 Service Unavailable，告知客户端当前无可用后端
		//    示例：3 个后端全部健康检查失败，status map 为空
		if errors.Is(err, errNoAvailableServer) {
			// [if] 无可用后端：返回 503
			// 客户端应实现重试逻辑，或切换到其他可用服务
			http.Error(w, errNoAvailableServer.Error(), http.StatusServiceUnavailable)
		} else {
			// [if 的 else] 非预期错误：返回 500 Internal Server Error
			// 理论上 nextServer 只返回 errNoAvailableServer，
			// 此分支作为防御性编程兜底
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// 转发请求到选中的后端
	server.ServeHTTP(w, req)
}

// AddServer 根据 dynamic.Server 配置添加一个后端处理器。
//
// 这是 Add 方法的便捷包装，从 dynamic.Server 结构体中提取
// Weight 和 Fenced 字段。
//
// 使用示例（在路由构建时调用）：
//
//	for _, srv := range config.Servers {
//	    // srv = {URL: "http://10.0.0.1:8080", Weight: intPtr(2), Fenced: false}
//	    lb.AddServer(srv.URL, handlerFor(srv.URL), srv)
//	}
func (b *Balancer) AddServer(name string, handler http.Handler, server dynamic.Server) {
	b.Add(name, handler, server.Weight, server.Fenced)
}

// Add 向负载均衡器中添加一个后端处理器。
//
// 参数：
//   - name: 后端唯一标识，用于 HRW 哈希计算和 status 追踪
//   - handler: 实际处理请求的 http.Handler
//   - weight: 权重指针，nil 默认为 1，<=0 会被忽略
//   - fenced: 是否处于优雅退出（draining）状态
//
// 添加行为：
//   - 新后端默认标记为健康（加入 status map）
//   - 如果 fenced=true，同时加入 fenced map，nextServer 将排除此后端
//   - 权重 <= 0 的后端直接忽略，不会添加到 handlers 列表中
//
// 使用示例：
//
//	// 正常后端，权重 2
//	lb.Add("http://10.0.0.1:8080", handler1, intPtr(2), false)
//
//	// 默认权重 1
//	lb.Add("http://10.0.0.2:8080", handler2, nil, false)
//
//	// 优雅退出中的后端（新请求不路由，已有连接继续处理）
//	lb.Add("http://10.0.0.3:8080", handler3, intPtr(1), true)
//
//	// 权重 <= 0 的后端不会被添加
//	lb.Add("http://10.0.0.4:8080", handler4, intPtr(0), false) // 忽略！
func (b *Balancer) Add(name string, handler http.Handler, weight *int, fenced bool) {
	w := 1
	if weight != nil {
		// [if] weight 指针非 nil，使用配置的权重值覆盖默认值 1
		// 示例：server.Weight = intPtr(3) → w = 3
		w = *weight
	}

	if w <= 0 { // non-positive weight is meaningless
		// [if] 权重 <= 0 的后端无意义，直接返回不添加
		// 原因：权重 0 意味着 score 始终为 0，永远不会被选中；
		// 负权重更无实际用途。
		//
		// 使用场景：通过配置 weight: 0 来临时禁用某个后端，
		// 而无需从配置中完全删除它。
		//
		// 示例：
		//   servers:
		//     - url: "http://backend-main:8080"
		//       weight: 2
		//     - url: "http://backend-exp:8080"
		//       weight: 0    ← 暂不启用，但保留配置
		return
	}

	h := &namedHandler{Handler: handler, name: name, weight: float64(w)}

	b.handlersMu.Lock()
	// 追加到 handlers 列表，保持添加顺序
	b.handlers = append(b.handlers, h)
	// 新添加的后端默认标记为健康（UP）
	b.status[name] = struct{}{}
	if fenced {
		// [if] 后端标记为 fenced（优雅退出）
		// fenced 后端仍在 status 中（表示仍然健康、还在服务），
		// 但 nextServer 选后端时会跳过 fenced 的后端，
		// 确保新请求不再路由到正在退出的 Pod。
		//
		// 典型场景（Kubernetes 滚动更新）：
		//   1. 新 Pod 启动，健康检查通过 → Add("pod-v2", handler, wt, false)
		//   2. 旧 Pod 收到 SIGTERM → SetStatus 检测到 → Add("pod-v1", handler, wt, true)
		//   3. 新请求全部路由到 pod-v2，pod-v1 处理完现有连接后退出
		b.fenced[name] = struct{}{}
	}
	b.handlersMu.Unlock()
}

// nextServer 根据客户端 key 使用 HRW 算法选出得分最高的健康后端。
//
// 选择流程：
//  1. 遍历所有 handlers，过滤出健康（在 status 中）且未被 fencing 的
//  2. 如果没有健康后端 → 返回 errNoAvailableServer
//  3. 对每个健康后端计算 HRW score = getNodeScore(handler, key)
//  4. 返回 score 最高的 handler
//
// 由于 HRW 的确定性，相同 key 始终选出相同后端（只要该后端仍在 healthy 集合中）。
//
// 关于 fencing 的排除逻辑：
//
//	fenced 后端仍在 status 中（健康），但 nextServer 会跳过它们。
//	这意味着：
//	  - 已有连接可以继续使用该后端（handler 仍然可用）
//	  - 新请求通过 HRW 不会选中该后端（因为被过滤掉了）
//
// 使用示例：
//
//	// key = "10.0.0.5", 健康后端: srv-a(weight=2), srv-c(weight=3)
//	// srv-b 已 DOWN
//	srv, err := balancer.nextServer("10.0.0.5")
//	// err == nil, srv.name == "srv-c"
//	// 因为 getNodeScore(srv-c, "10.0.0.5") > getNodeScore(srv-a, "10.0.0.5")
func (b *Balancer) nextServer(key string) (*namedHandler, error) {
	b.handlersMu.RLock()
	var healthy []*namedHandler
	for _, h := range b.handlers {
		if _, ok := b.status[h.name]; ok {
			// [if] 后端健康（在 status map 中存在）
			// 示例：status["http://backend:8080"] 存在 → 后端 UP
			if _, fenced := b.fenced[h.name]; !fenced {
				// [if] 后端未被 fencing（不在 fenced map 中，或在但值为 false）
				// 只有同时满足 健康 + 未 fencing 的后端才能接收新请求。
				//
				// 被排除的情况：
				//   1. 不在 status 中 → DOWN，跳过
				//   2. 在 fenced 中 → 优雅退出，跳过（但 handler 仍在服务已有连接）
				//
				// 示例：
				//   handlers = [srv-a, srv-b, srv-c]
				//   status   = {srv-a, srv-b, srv-c}  ← 全部 UP
				//   fenced   = {srv-b}                ← srv-b 正在退出
				//   → healthy = [srv-a, srv-c]         ← 只有 a 和 c 接收新请求
				healthy = append(healthy, h)
			}
		}
	}
	b.handlersMu.RUnlock()

	if len(healthy) == 0 {
		// [if] 所有后端都不可用（全 DOWN 或全 fenced）
		// 返回 errNoAvailableServer → ServeHTTP 将返回 503
		//
		// 示例场景：
		//   1. 所有 3 个后端健康检查都失败 → status 为空
		//   2. 所有后端都在 fencing 中 → healthy 为空（虽然 status 中有它们）
		//   3. handlers 列表为空（未添加任何后端）
		return nil, errNoAvailableServer
	}

	// HRW 核心选择逻辑：遍历所有健康后端，找出 score 最高的
	var handler *namedHandler
	score := 0.0
	for _, h := range healthy {
		s := getNodeScore(h, key)
		if s > score {
			// [if] 当前后端的得分严格大于已记录的最高分
			// 更新最优选择。
			//
			// 为什么使用严格大于 (>) 而不是 >=：
			//   保证结果确定——当两个后端得分相同时，选择先遍历到的那个。
			//   由于 handlers 列表是有序的（按 Add 顺序），这提供了可预测的 tie-breaking。
			//
			// 示例（3 个后端，client IP = 10.0.0.5）：
			//   遍历 srv-a: s=0.43, score=0.0 → 0.43 > 0.0 → 选中 srv-a
			//   遍历 srv-b: s=0.15, score=0.43 → 0.15 < 0.43 → 跳过
			//   遍历 srv-c: s=0.31, score=0.43 → 0.31 < 0.43 → 跳过
			//   → 最终选中 srv-a
			handler = h
			score = s
		}
	}
	b.log.Debug("Service selected by HRW", zap.String("service", handler.name))

	return handler, nil
}
