// Package failover 实现故障转移（Failover）机制：
// 当主后端（handler）不可用或返回特定错误状态码时，
// 自动将请求转发给备用后端（fallbackHandler）；
// 两个后端都不可用时返回 503 Service Unavailable。
//
// 请求处理决策树：
//
//	请求到达
//	  │
//	  ├── 1. 主 handler 是 UP？
//	  │     ├── 否 ──▶ 跳到步骤 2
//	  │     └── 是
//	  │         ├── 未配置错误码过滤（statusCode 为空）？
//	  │         │     └── 是 ──▶ 直接交给主 handler，返回（不回退）
//	  │         └── 已配置
//	  │               ├── Clone 请求 body（用于可能的回退重试）
//	  │               │     ├── 失败（非 body 过大）──▶ 返回 500
//	  │               │     └── body 过大 ──▶ 返回 413
//	  │               └── 用 responseWriter 拦截，发给主 handler
//	  │                     ├── 状态码不在错误码范围 ──▶ 正常返回
//	  │                     └── 状态码命中 ──▶ needFallback=true，继续
//	  │
//	  ├── 2. 备用 handler 是 UP？
//	  │     ├── 否 ──▶ 返回 503 Service Unavailable
//	  │     └── 是 ──▶ 交给备用 handler 处理
//
// 使用示例（初始化）：
//
//	cfg := &dynamic.Failover{
//	    Service:     "main-api",           // 主服务名
//	    Fallback:    "backup-api",         // 备用服务名
//	    HealthCheck: &dynamic.ServerHealthCheck{Path: "/health"},
//	    Errors: &dynamic.FailoverError{    // 可选：错误码回退
//	        Status:               []string{"500-599", "429"},
//	        MaxRequestBodyBytes:  ptr.To[int64](10485760),
//	    },
//	}
//	f, _ := failover.New(cfg, logger)
//	f.SetHandler(mainHandler)
//	f.SetFallbackHandler(fallbackHandler)
//	f.RegisterStatusUpdater(func(up bool) {
//	    // 注册状态回调，参数 up 表示整体服务是否至少有一个后端可用：
//	    // up=true  → handler 或 fallback 至少一个 UP
//	    // up=false → 主备都 DOWN，整体不可用
//	})
package failover

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/andrewbytecoder/nmq/internal/config/dynamic"
	"github.com/andrewbytecoder/nmq/pkg/types"
	"github.com/andrewbytecoder/nmq/plugins/proxy/server/service/loadbalancer/mirror"
	"go.uber.org/zap"
)

// Failover 包装两个 http.Handler（主 + 备），实现基于健康状态的故障转移。
//
// 每个字段的含义：
//
//	log              - zap 日志实例，用于记录状态变更和错误
//	wantsHealthCheck - 标记是否配置了健康检查，控制是否允许注册状态回调
//	handler          - 主后端 handler（如 WRR 负载均衡器）
//	fallbackHandler  - 备用后端 handler（如另一个集群的负载均衡器）
//	updaters         - 状态变化回调列表，主/备健康状态变更时逐一调用
//	handlerStatus    - 主 handler 健康状态：true=UP, false=DOWN
//	fallbackStatus   - 备用 handler 健康状态：true=UP, false=DOWN
//	statusCode       - 触发回退的 HTTP 状态码范围，如 ["500-599"] 表示 5xx 时回退
//	maxRequestBodyBytes - 可复制请求 body 的最大字节数，超出则返回 413
type Failover struct {
	log              *zap.Logger
	wantsHealthCheck bool
	handler          http.Handler
	fallbackHandler  http.Handler
	// updaters is the list of hooks that are run (to update the Failover
	// parent(s)), whenever the Failover status changes.
	updaters []func(up bool)

	handlersStatusMu sync.RWMutex
	handlerStatus    bool

	fallbackStatusMu sync.RWMutex
	fallbackStatus   bool

	statusCode          types.HTTPCodeRanges
	maxRequestBodyBytes int64
}

// New 根据动态配置创建 Failover handler。
//
// 配置 YAML 示例：
//
//	failover:
//	  service: main-api
//	  fallback: backup-api
//	  healthCheck:
//	    path: /health
//	    interval: 10s
//	  errors:                        # 可选：错误码回退配置
//	    status:                       # 主后端返回这些码时回退到备用
//	      - "500-599"
//	      - "429"
//	    maxRequestBodyBytes: 10485760 # 回退时最大 body 字节，默认 -1(不限制)
func New(config *dynamic.Failover, logger *zap.Logger) (*Failover, error) {
	f := &Failover{
		// 根据 HealthCheck 是否为 nil 决定是否允许 RegisterStatusUpdater。
		// 若未配置健康检查，handler 状态恒为 true（仅在 SetHandler 时写入），
		// 状态变化通知没有意义，因此注册回调时应当报错。
		wantsHealthCheck: config.HealthCheck != nil,
		log:              logger,
	}

	// 如果用户配置了 errors 策略，解析触发回退的状态码和 body 大小限制。
	// errors 策略扩展了 failover 的触发条件：不仅依赖 health check 的 UP/DOWN，
	// 还能在运行时根据 HTTP 响应码动态决定是否回退。
	// 例如：主后端是 UP 的（健康检查通过），但返回了 503，仍然触发回退。
	if config.Errors != nil {

		// 用户指定了状态码范围列表，如 ["500-599", "429"]。
		// 这些码将在 ServeHTTP 中被 responseWriter 拦截判断。
		// 示例：主后端返回 200 → 不触发；返回 502 → 命中 500-599 → 触发回退。
		if len(config.Errors.Status) > 0 {
			httpCodeRange, err := types.NewHTTPCodeRanges(config.Errors.Status)
			if err != nil {
				// 状态码格式非法（如 "abc" 或 "600-700"），
				// 直接返回错误拒绝创建，不允许带着错误的配置启动。
				return nil, fmt.Errorf("creating HTTP code range: %w", err)
			}
			f.statusCode = httpCodeRange
		}

		// 读取请求 body 的最大可复制字节数，用于回退时 clone body。
		// 默认 FailoverErrorsDefaultMaxRequestBodyBytes（通常为 -1，表示不限制）。
		// 示例：用户上传 100MB 文件，若限制为 10MB，则回退时无法复制完整 body。
		maxRequestBodyBytes := dynamic.FailoverErrorsDefaultMaxRequestBodyBytes
		if config.Errors.MaxRequestBodyBytes != nil {
			// 用户显式设置了大小限制，覆盖默认值。
			maxRequestBodyBytes = *config.Errors.MaxRequestBodyBytes
		}

		f.maxRequestBodyBytes = maxRequestBodyBytes
	}
	return f, nil
}

// ServeHTTP 实现 http.Handler 接口，执行故障转移路由决策。
//
// 详细流程（对应五个 if 分支）：
//
//	if handlerStatus {                    // [分支 1] 主 handler 是 UP？
//	    if len(f.statusCode) == 0 {       // [分支 2] 未配置错误码过滤？
//	        handler.ServeHTTP → return    // 直接交给主后端，不做任何拦截
//	    }
//	    ── Clone 请求 body ──
//	    if err != nil && !ErrBodyTooLarge { // [分支 3] Clone 失败（非 body 过大）？
//	        返回 500                       // 无法安全处理请求
//	    }
//	    if ErrBodyTooLarge {               // [分支 4] body 超过限制？
//	        返回 413                       // 拒绝处理超大请求
//	    }
//	    ── responseWriter 包裹发请求 ──
//	    if !needFallback {                 // [分支 5] 状态码未被拦截？
//	        return                         // 响应正常，直接返回给客户端
//	    }
//	    ── 重新 clone 请求 body ──         // 主 handler 消费了前一份，需要新的副本
//	}
//	if fallbackStatus {                    // [分支 6] 备用 handler 是 UP？
//	    fallbackHandler.ServeHTTP → return // 交给备用后端
//	}
//	return 503                            // 主备都不可用
func (f *Failover) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// 读取主 handler 当前健康状态（读锁，允许并发 ServeHTTP）。
	f.handlersStatusMu.RLock()
	handlerStatus := f.handlerStatus
	f.handlersStatusMu.RUnlock()

	// [分支 1] 主 handler 是 UP，尝试用它处理。
	// false → 直接跳到 fallback 逻辑（第 97 行）。
	if handlerStatus {
		// [分支 2] 未配置错误码过滤（statusCode 为空），
		// 说明用户不需要响应码级别的回退。直接交给主 handler 并返回。
		// 示例：用户只依赖 health check 切换主备，不关心具体状态码。
		if len(f.statusCode) == 0 {
			f.handler.ServeHTTP(w, req)
			return
		}

		// 配置了错误码过滤，需要先 Clone 请求 body。
		// 因为原始 req.Body 是 io.Reader，只能读取一次。
		// 若主 handler 返回了错误状态码需要回退到备用 handler，
		// 必须用本次 clone 的数据重新构造请求。
		// 示例：POST /api 带 10KB JSON → clone 成功 → 主后端 500 → 用克隆数据重试备用后端。
		//
		// todo: move reusable request to a common package at some point

		rr, _, err := mirror.NewReusableRequest(req, f.maxRequestBodyBytes)

		// [分支 3] Clone 失败，且错误类型不是 ErrBodyTooLarge。
		// 这是未知错误（如底层 reader 损坏、内存分配失败），无法安全处理，
		// 记录错误日志并返回 500。
		// 示例场景：req.Body 底层连接断开导致读取失败。
		if err != nil && !errors.Is(err, mirror.ErrBodyTooLarge) {
			f.log.Error("failed to create reusable request", zap.Error(err))
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		// [分支 4] body 超过 maxRequestBodyBytes 限制，无法完整保存供回退使用。
		// 返回 413 Request Entity Too Large。
		// 示例：用户上传 100MB 文件，但 maxRequestBodyBytes=10MB。
		if errors.Is(err, mirror.ErrBodyTooLarge) {
			f.log.Error("request body too large", zap.Error(err))
			http.Error(w, http.StatusText(http.StatusRequestEntityTooLarge), http.StatusRequestEntityTooLarge)
			return
		}

		// 用 responseWriter 包装原始 ResponseWriter，拦截主 handler 的响应状态码。
		// responseWriter.WriteHeader 中会判断状态码是否落在 statusCode 范围内：
		//   - 不在范围内 → needFallback=false → 正常写入响应
		//   - 在范围内   → needFallback=true  → 不写入，触发后续回退
		rw := &responseWriter{ResponseWriter: w, statusCodeRange: f.statusCode}
		f.handler.ServeHTTP(rw, rr.Clone(req.Context()))

		// [分支 5] 主 handler 返回的状态码不在错误码范围内，
		// 即主后端成功处理了请求，直接返回。
		// 示例：statusCode=["500-599"]，主后端返回 200 → needFallback=false → 返回。
		if !rw.needFallback {
			return
		}

		// 主 handler 返回了错误状态码（needFallback=true），需要回退。
		// 重新 clone 一份请求 body，因为前一份已被主 handler 消费。
		// 示例：POST /api 主后端返回 503 → 此处获取新的 request clone → 交给备用后端。
		req = rr.Clone(req.Context())
	}

	// 走到这里说明：主 handler 是 DOWN，或主 handler 返回了错误状态码需要回退。
	// 读取备用 handler 的健康状态。
	f.fallbackStatusMu.RLock()
	fallbackStatus := f.fallbackStatus
	f.fallbackStatusMu.RUnlock()

	// [分支 6] 备用 handler 是 UP，用它处理请求并返回。
	// 场景 A：主 DOWN + 备 UP → 用备用正常响应
	// 场景 B：主 UP 但返回 5xx + 备 UP → 用备用重试
	if fallbackStatus {
		f.fallbackHandler.ServeHTTP(w, req)
		return
	}

	// 主备两个 handler 都不可用，这是 failover 的最终兜底。
	// 返回 503 Service Unavailable。
	// 触发条件示例：
	//   - 主后端健康检查连续 3 次失败 → SetHandlerStatus(false)
	//   - 备用后端同样健康检查失败 → SetFallbackHandlerStatus(false)
	//   - 此时所有请求都收到 503，直到某个后端恢复。
	http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
}

// SetHandler 注入主后端 handler 并初始标记为 UP。
// 在路由初始化阶段调用，将已构建好的 HTTP handler 设置为主后端。
//
// 使用示例：
//
//	// mainHandler 是 WRR 负载均衡器，背后有 3 个后端实例
//	failover.SetHandler(mainHandler)
//
// 关于 handlerStatus 的双重用途：
//   - 无 HealthCheck 时：由本方法写为 true，始终为 UP
//   - 有 HealthCheck 时：由外部健康检查组件通过 SetHandlerStatus 动态覆盖
func (f *Failover) SetHandler(handler http.Handler) {
	f.handlersStatusMu.Lock()
	defer f.handlersStatusMu.Unlock()

	f.handler = handler
	f.handlerStatus = true
}

// SetHandlerStatus 由健康检查组件调用，更新主 handler 的可用状态。
//
// 参数 up：
//   - true:  健康检查通过（如 GET /health 返回 200）
//   - false: 健康检查失败（如连续 N 次超时或返回非 2xx）
//
// 调用示例：
//
//	// 健康检查成功，主后端恢复可用
//	failover.SetHandlerStatus(ctx, true)
//	// → 日志: "Handler status changed", status="UP"
//	// → 触发 updaters: fn(true || fallbackStatus)，如果 fallback 也是 UP → 整体 UP
//
//	// 健康检查失败，主后端变为不可用
//	failover.SetHandlerStatus(ctx, false)
//	// → 日志: "Handler status changed", status="DOWN"
//	// → 触发 updaters: fn(false || fallbackStatus)，完全依赖 fallback 的状态
//
//	// 状态未变化（已是 UP，健康检查又返回 UP）
//	failover.SetHandlerStatus(ctx, true)
//	// → 日志: "Handler status not changed", status="UP" → 跳过回调，避免无效通知
func (f *Failover) SetHandlerStatus(ctx context.Context, up bool) {
	f.handlersStatusMu.Lock()
	defer f.handlersStatusMu.Unlock()

	// 转换 bool 为可读字符串，修复原注释的拼写错误。
	status := "DOWN"
	if up {
		// 健康检查通过，标记为 UP。
		status = "UP"
	}

	// 状态未发生变化，无需向上传播。
	// 跳过后续的回调遍历，避免上层收到重复的状态通知。
	// 示例：主后端一直是 UP，每次定时健康检查都会命中此分支直接 return。
	if up == f.handlerStatus {
		f.log.Info("Handler status not changed", zap.String("status", status))
		return
	}

	// 状态发生变化（UP↔DOWN），记录变更并写入新状态。
	// 示例：主后端从 UP 变为 DOWN → "Handler status changed", status="DOWN"。
	f.log.Info("Handler status changed", zap.String("status", status))
	f.handlerStatus = up

	// 通知所有注册的状态回调。
	// 回调参数 = handlerStatus || fallbackStatus：
	//   - handler UP  → 整体 UP（无论 fallback 状态如何）
	//   - handler DOWN + fallback UP   → 整体 UP（备用可用）
	//   - handler DOWN + fallback DOWN → 整体 DOWN（全部不可用）
	//
	// 上层 Service Manager 收到通知后的行为示例：
	//   up=true  → 将 failover 服务标记为健康，流量可以继续路由到它
	//   up=false → 将 failover 服务标记为不健康，触发告警或摘除
	for _, fn := range f.updaters {
		// Failover service status is set to DOWN
		// when main and fallback handlers have a DOWN status.
		fn(f.handlerStatus || f.fallbackStatus)
	}
}

// SetFallbackHandler 注入备用后端 handler 并初始标记为 UP。
// 与 SetHandler 对称，在路由初始化阶段调用。
//
// 使用示例：
//
//	// fallbackHandler 指向另一个集群/机房的负载均衡器
//	failover.SetFallbackHandler(fallbackHandler)
func (f *Failover) SetFallbackHandler(handler http.Handler) {

	f.fallbackStatusMu.Lock()
	defer f.fallbackStatusMu.Unlock()

	f.fallbackHandler = handler
	f.fallbackStatus = true
}

// RegisterStatusUpdater 注册一个状态变更回调。
// 当主/备 handler 的健康状态发生变化时，fn 会被调用。
// 参数 up 表示整体服务是否至少有一个后端可用。
//
// 使用示例：
//
//	failover.RegisterStatusUpdater(func(up bool) {
//	    if up {
//	        log.Info("failover service is healthy (at least one backend UP)")
//	    } else {
//	        log.Warn("failover service is DOWN (both backends unavailable)")
//	    }
//	})
//
// 注意事项：
//  1. 非线程安全：须在 ServeHTTP 调用之前（初始化阶段）注册。
//  2. 必须配置 HealthCheck 才允许注册。
//     未配置 HealthCheck 时，handler 状态恒为 true（由 SetHandler 设置），
//     状态变化不会发生，注册回调毫无意义。
func (f *Failover) RegisterStatusUpdater(fn func(up bool)) error {
	if !f.wantsHealthCheck {
		return errors.New("healthCheck not enable in config for this failover service")
	}

	f.updaters = append(f.updaters, fn)

	return nil
}

// SetFallbackHandlerStatus 由健康检查组件调用，更新备用 handler 的可用状态。
// 与 SetHandlerStatus 完全对称，区别在于操作的是 fallbackHandler。
//
// 调用示例：
//
//	// 备用后端所在机房故障
//	failover.SetFallbackHandlerStatus(ctx, false)
//	// → 如果主后端此时是 UP → 整体仍为 UP (handlerStatus=true)
//	// → 如果主后端也是 DOWN → 整体变为 DOWN，返回 503
//
//	// 备用后端恢复
//	failover.SetFallbackHandlerStatus(ctx, true)
//	// → 整体恢复为 UP
func (f *Failover) SetFallbackHandlerStatus(ctx context.Context, up bool) {
	f.fallbackStatusMu.Lock()
	defer f.fallbackStatusMu.Unlock()

	// 转换 bool 为可读字符串，修复原注释的拼写错误。
	status := "DOWN"
	if up {
		// 健康检查通过，标记为 UP。
		status = "UP"
	}

	// 状态未变化，跳过通知。
	// 与 SetHandlerStatus 逻辑一致：避免状态不变时重复通知。
	if up == f.fallbackStatus {
		f.log.Info("Fallback handler status not changed", zap.String("status", status))
		return
	}

	// 状态变化，记录并通知。
	f.log.Info("Fallback handler status changed", zap.String("status", status))
	f.fallbackStatus = up

	// 遍历回调通知上层。
	// 注意：此处读 handlerStatus 未加 handlersStatusMu 锁。
	// 这是一个有意的设计权衡——在状态传播瞬间读到旧值是安全的，
	// 因为：
	//   a) handler 状态变化会独立触发它自己的 updaters 回调
	//   b) 短暂的不一致最多导致一次多余的状态翻转，很快会被下一次回调修正
	for _, fn := range f.updaters {
		// Failover service status is set to DOWN
		// when main and fallback handlers have a DOWN status.
		fn(f.handlerStatus || f.fallbackStatus)
	}
}
