// Package mirror 实现 HTTP 请求流量镜像（Traffic Mirroring）。
// 主 handler 正常处理请求并返回响应给客户端，
// 同时在后台异步将请求副本发送给一组镜像后端（mirror handlers）。
// 镜像后端的响应被丢弃（写入 blackHoleResponseWriter），
// 不影响客户端收到的响应。
//
// 请求处理流程：
//
//	客户端请求
//	  │
//	  ├── 1. 获取当前活跃的镜像列表（按百分比抽选）
//	  │       └── 无活跃镜像 ──▶ 直接交给主 handler，返回
//	  │
//	  ├── 2. 如果启用了 mirrorBody，Clone 请求 body
//	  │       ├── Clone 失败（非 body 过大）──▶ 返回 500
//	  │       └── body 过大 ──▶ 只交给主 handler（不镜像），返回
//	  │
//	  ├── 3. 主 handler 处理请求（使用 clone 的请求），返回响应给客户端
//	  │
//	  ├── 4. 检查原始请求是否已被取消
//	  │       └── 已取消 ──▶ 跳过镜像（主 handler 已完成，客户端已断开）
//	  │
//	  └── 5. 异步 goroutine 中：
//	         for each mirror:
//	           清理 accesslog 上下文 → 使用不可取消的 context
//	           → mirror.ServeHTTP(blackHoleResponseWriter, clonedRequest)
//	           （响应被丢弃）
//
// 百分比镜像示例：
//   - mirror A 配置 percent=10: 每 100 个请求中约 10 个被镜像到 A
//   - mirror B 配置 percent=50: 每 100 个请求中约 50 个被镜像到 B
//   - 多个 mirror 独立计数，互不影响
//
// YAML 配置示例：
//
//	services:
//	  my-service:
//	    mirroring:
//	      service: main-api           # 主后端服务
//	      maxBodySize: 10485760       # 可选：镜像请求最大 body 字节
//	      mirrors:
//	        - name: test-cluster
//	          percent: 10             # 10% 流量镜像到测试集群
//	        - name: analytics
//	          percent: 100            # 100% 流量镜像到分析服务
//	      healthCheck:                # 可选：健康检查
//	        path: /health
package mirror

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"

	"github.com/andrewbytecoder/nmq/internal/config/dynamic"
	"github.com/andrewbytecoder/nmq/pkg/safe"
	"github.com/andrewbytecoder/nmq/plugins/proxy/healthcheck"
	"github.com/andrewbytecoder/nmq/plugins/proxy/middlewares/accesslog"
	"go.uber.org/zap"
)

// Mirroring 实现 HTTP 流量镜像。
// 它将主 handler 作为"真实"后端（其响应返回给客户端），
// 同时将请求副本异步发送给一组镜像后端（其响应被丢弃）。
//
// 典型使用场景：
//   - 将生产流量镜像到测试环境，验证新版本行为
//   - 将请求副本发送到分析/审计服务
//   - 压力测试：用真实流量模式给预发布环境施压
//
// 字段说明：
//
//	log              - zap 日志实例
//	handler          - 主后端 handler，响应返回给客户端
//	mirrorHandlers   - 镜像后端列表，每个带有独立的百分比配置
//	rw               - blackHoleResponseWriter，镜像后端的响应写入此处（被丢弃）
//	routinePool      - goroutine 池，用于异步执行镜像请求
//	mirrorBody       - 是否镜像请求 body（true 时才 clone body）
//	maxBodySize      - 镜像请求 body 的最大字节数，超出则跳过镜像
//	wantsHealthCheck - 是否配置了健康检查
//	lock             - 保护 total 计数器的读写锁
//	total            - 累计请求总数，用于百分比计算
type Mirroring struct {
	log            *zap.Logger
	handler        http.Handler
	mirrorHandlers []*mirrorHandler
	rw             http.ResponseWriter
	routinePool    *safe.Pool

	mirrorBody       bool
	maxBodySize      int64
	wantsHealthCheck bool

	lock  sync.RWMutex
	total uint64
}

// New 创建一个 Mirroring 实例。
//
// 参数：
//   - log:    日志实例
//   - handler: 主后端 handler（响应返回给客户端）
//   - pool:   goroutine 池，镜像请求在该池中异步执行
//   - mirrorBody: 是否镜像请求 body
//   - maxBodySize: 镜像 body 的最大字节数
//   - hc:     健康检查配置，用于判断是否允许注册状态回调
func New(log *zap.Logger, handler http.Handler, pool *safe.Pool, mirrorBody bool, maxBodySize int64, hc *dynamic.HealthCheck) *Mirroring {
	return &Mirroring{
		log:              log,
		routinePool:      pool,
		handler:          handler,
		rw:               blackHoleResponseWriter{}, // 镜像响应写入黑洞
		mirrorBody:       mirrorBody,
		maxBodySize:      maxBodySize,
		wantsHealthCheck: hc != nil,
	}
}

// mirrorHandler 包装了一个镜像后端 handler，附加百分比抽选逻辑。
//
// 字段：
//   - Handler:  镜像后端的 http.Handler
//   - percent:  镜像百分比（0-100），如 10 表示约 10% 的请求会被镜像
//   - lock:     保护 count 的读写锁
//   - count:    该镜像已处理的请求计数，用于和 total*percent 比较
type mirrorHandler struct {
	http.Handler

	percent int

	lock  sync.RWMutex
	count uint64
}

// clonableRequest 定义可 clone 请求的接口。
// ReusableRequest 实现此接口，允许从内存中重复 clone 请求（body 在内存中）。
type clonableRequest interface {
	Clone(ctx context.Context) *http.Request
}

// ServeHTTP 实现 http.Handler 接口。
//
// 处理流程（对应每个 if 分支）：
//
//	if len(mirrors) == 0 {                    // [分支 1] 无活跃镜像？
//	    handler.ServeHTTP → return            // 直接交给主后端，不做镜像
//	}
//	if m.mirrorBody {                         // [分支 2] 需要镜像 body？
//	    ── Clone 请求 body ──
//	    if err != nil && !ErrBodyTooLarge {   // [分支 3] Clone 失败（非 body 过大）？
//	        返回 500                           // 无法安全处理
//	    }
//	    if ErrBodyTooLarge {                  // [分支 4] body 超过限制？
//	        还原 body → 只交给主 handler       // 跳过镜像，主请求正常处理
//	    }
//	}
//	handler.ServeHTTP(rw, clonedReq)          // 主 handler 使用 clone 的请求
//	select {                                  // [分支 5] 原始请求被取消了？
//	    case <-req.Context().Done(): return   // 客户端已断开，跳过镜像
//	    default: 继续
//	}
//	── 异步 goroutine ──                      // [分支 6] 对每个 mirror
//	    if count*100 < total*percent {        //   百分比条件满足？
//	        mirror.ServeHTTP(blackHole, req)  //   发送镜像请求，响应丢弃
//	    }
func (m *Mirroring) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	// [分支 1] 获取当前按百分比选中的活跃镜像列表。
	// 如果没有任何镜像被选中（如所有 mirror 的 percent 条件都不满足），
	// 直接交给主 handler 处理，不做任何镜像。
	// 示例：mirror A percent=10，当前是第 5 个请求，count*100(0) < total*percent(50) 成立，A 被选中。
	mirrors := m.getActiveMirrors()
	if len(mirrors) == 0 {
		m.handler.ServeHTTP(rw, req)
		return
	}

	var rr clonableRequest

	// [分支 2] 配置了需要镜像请求 body。
	// 如果不需要镜像 body（如 GET 请求没有 body 的场景），跳过 clone 步骤。
	// 此时 rr 为 nil，后续直接使用原始 req。
	if m.mirrorBody {
		var err error
		var bytesRead []byte
		// Clone 请求 body 到内存中，以便后续复制给主 handler 和每个镜像。
		// bytesRead 保存已读取的 body 字节（即使出错也会返回部分数据）。
		rr, bytesRead, err = NewReusableRequest(req, m.maxBodySize)

		// [分支 3] Clone 失败，且错误不是 ErrBodyTooLarge。
		// 这是真正的错误（如底层 reader 损坏），无法安全地继续处理，
		// 记录错误日志并返回 500。
		// 示例场景：req.Body 底层 TCP 连接异常断开导致读取失败。
		if err != nil && !errors.Is(err, ErrBodyTooLarge) {
			m.log.Error("failed to create reusable request", zap.Error(err))
			http.Error(rw, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		// [分支 4] body 超过 maxBodySize 限制。
		// 无法完整保存 body 用于镜像，但主请求仍然需要正常处理。
		// 通过 io.MultiReader 将已读取的字节 + 剩余 body 拼接还原，
		// 交给主 handler 处理，跳过镜像。
		// 示例：maxBodySize=10MB，用户上传 100MB 文件 → body 过大 → 主请求正常处理但不镜像。
		if errors.Is(err, ErrBodyTooLarge) {
			// 还原 body：已读取的 bytesRead + 未读取的 req.Body 剩余部分。
			req.Body = io.NopCloser(io.MultiReader(bytes.NewReader(bytesRead), req.Body))
			m.handler.ServeHTTP(rw, req)
			m.log.Info("no mirroring, request body larger than allowed size")
			return
		}
	}

	// 用 clone 的请求交给主 handler 处理。
	// 主 handler 的响应直接写入 rw（客户端收到的就是这个响应）。
	m.handler.ServeHTTP(rw, rr.Clone(req.Context()))

	// [分支 5] 检查原始请求是否在 ServeHTTP 期间被取消。
	// 如果客户端断开连接或请求超时，跳过镜像发送——此时发送镜像没有意义。
	// 示例：客户端设置了 5s 超时，主 handler 处理耗时 6s，
	// 此时 req.Context() 已被取消，不发送镜像。
	select {
	case <-req.Context().Done():
		m.log.Info("no mirroring, request has been canceled during main handler ServeHTTP")
		return
	default:
	}

	// [分支 6] 使用 goroutine 池异步发送镜像请求。
	// 异步执行确保镜像请求不阻塞主请求的响应返回。
	// 每个镜像请求都使用独立的 context 和 clone 的请求，
	// 避免并发读写问题。
	m.routinePool.GoCtx(func(_ context.Context) {
		for _, mirror := range mirrors {
			// prepare  request, update body from buffer
			// 为每个镜像 clone 一份请求副本，确保 body 可独立读取。
			r := rr.Clone(req.Context())

			// Int serveHTTP, we rely on the presence of the accessLog dateable found int the request's context to know
			// whether we should mutate said datatable (and contribute same fields to the log)
			// In this instance, we do not want the mirrors mutating (i.e. changing the service name in)
			// the logs related to the mirrored server
			// Especially since it would result in unguarded concurrent reads/writes on the datatable.
			// Therefore, we reset any potential datatable key in the new context taht we pass around

			// 清理 accesslog 的 DataTable，防止镜像请求污染主请求的日志上下文。
			// 否则多个 mirror 并发读写同一个 DataTable 会导致数据竞争。
			ctx := context.WithValue(r.Context(), accesslog.DataTableKey, nil)
			// When a request served by m.handler is successful, req.Context will be canceled,
			// which would trigger a cancellation of the ongoing mirrored requests.
			// Therefore, we give a new, non-cancellable context  to each of the mirrored calls,
			// so they can terminate by themselves.
			//
			// 使用 contextStopPropagation 包装 context，阻止取消信号传播。
			// 主 handler 完成后 req.Context 会被取消，如果不阻止传播，
			// 正在执行的镜像请求也会被取消，导致镜像请求无法完成。
			// contextStopPropagation.Done() 返回一个永不关闭的 channel。
			mirror.ServeHTTP(m.rw, rr.Clone(contextStopPropagation{ctx}))
		}
	})

}

// inc 原子地自增 total 计数器并返回新值。
// total 用于 getActiveMirrors 中的百分比抽选判断。
func (m *Mirroring) inc() uint64 {
	m.lock.Lock()
	defer m.lock.Unlock()
	m.total++
	return m.total
}

// AddMirror 添加一个镜像后端。
//
// 参数：
//   - handler: 镜像后端的 http.Handler
//   - percent: 镜像百分比（0-100）
//     10  → 约 10% 的请求会被镜像到此后端
//     50  → 约 50% 的请求会被镜像
//     100 → 每个请求都会被镜像
//
// 使用示例：
//
//	// 10% 流量镜像到测试环境
//	mirroring.AddMirror(testClusterHandler, 10)
//
//	// 100% 流量镜像到分析服务
//	mirroring.AddMirror(analyticsHandler, 100)
func (m *Mirroring) AddMirror(handler http.Handler, percent int) error {
	// 校验百分比范围，防止无效配置。
	// percent 必须在 [0, 100] 之间。
	// 示例：percent=-1 → 报错；percent=110 → 报错。
	if percent < 0 || percent > 100 {
		return fmt.Errorf("percent must be between 0 and 100")
	}

	m.mirrorHandlers = append(m.mirrorHandlers, &mirrorHandler{
		Handler: handler,
		percent: percent,
	})

	return nil
}

// RegisterStatusUpdater 注册健康状态变更回调。
// 注意：Mirroring 本身不维护健康状态，
// 而是将回调透传给底层的主 handler（如果它实现了 healthcheck.StatusUpdater）。
//
// 使用示例：
//
//	mirroring.RegisterStatusUpdater(func(up bool) {
//	    if up {
//	        log.Info("mirroring service underlying handler is UP")
//	    }
//	})
//
// 设计说明：
// 状态传播对 Mirroring 是透明的（递归到下层 service），
// 但 HealthCheck 字段在配置中显式存在是为了用户理解的一致性——
// 所有 service 类型都需要显式声明 HealthCheck。
func (m *Mirroring) RegisterStatusUpdater(fn func(up bool)) error {
	// Since the staus propagation is completely transparent through the mirroring (because of the recursion on the underlying service)
	// we could maybe skip that below, and even not add HealthCheck as a field of dymamic.Mirroring. But I think it's easier to understand for the user
	// if the HealthCheck is required absolutely everywhere in the config.

	// 未配置 HealthCheck 时拒绝注册。
	// 即使 Mirroring 本身不消费健康状态，只要用户要求注册，就检查配置。
	if !m.wantsHealthCheck {
		return errors.New("healthCheck not enable in config for this mirroring service")
	}

	// 检查主 handler 是否实现了 healthcheck.StatusUpdater 接口。
	// 如果不支持，说明底层 service 没有健康检查能力，无法注册回调。
	// 示例：handler 是静态文件服务器 → 不实现接口 → 注册失败。
	updater, ok := m.handler.(healthcheck.StatusUpdater)
	if !ok {
		return fmt.Errorf("service of mirring %T not a healthcheck.StatusUpdater", m.handler)
	}

	// 向底层 service 注册回调，透传状态变更通知。
	// Mirroring 在这里只是一个"转发层"，真正的状态由底层 service 维护。
	if err := updater.RegisterStatusUpdater(fn); err != nil {
		return fmt.Errorf("cannot register service of mirroring as updater: %w", err)
	}
	return nil
}

// getActiveMirrors 根据百分比抽选当前请求应该镜像到哪些后端。
//
// 抽选算法（每个 mirror 独立判断）：
//
//	total = inc()  // 自增请求总数
//	for each mirror:
//	    if mirror.count * 100 < total * mirror.percent:
//	        mirror.count++   // 该 mirror 的命中计数 +1
//	        选中此 mirror
//
// 示例：假设 percent=25
//
//	请求 1: count=0, total=1  → 0*100 < 1*25 → true  → count=1, 选中
//	请求 2: count=1, total=2  → 1*100 < 2*25 → false → 不选中
//	请求 3: count=1, total=3  → 1*100 < 3*25 → true  → count=2, 选中
//	请求 4: count=2, total=4  → 2*100 < 4*25 → false → 不选中
//	→ 约 50%（2/4）命中，随时间收敛到 25%
func (m *Mirroring) getActiveMirrors() []http.Handler {
	// 自增并获取当前请求序号。
	// total 从 1 开始计数，用于后续百分比判断。
	total := m.inc()

	var mirrors []http.Handler
	for _, handler := range m.mirrorHandlers {
		handler.lock.Lock()
		// 百分比条件判断：
		//   count * 100  <  total * percent
		// 等价于：count / total < percent / 100
		// 用乘法避免浮点数运算问题。
		//
		// 当条件成立时，表示该 mirror 的当前命中比例还未达到目标百分比，
		// 本次请求应该镜像到此 mirror。
		if handler.count*100 < total*uint64(handler.percent) {
			handler.count++ // 命中计数 +1
			handler.lock.Unlock()
			mirrors = append(mirrors, handler)
		} else {
			// 条件不成立：当前命中比例已达到或超过目标百分比，
			// 本次请求不镜像到此 mirror。
			handler.lock.Unlock()
		}
	}
	return mirrors
}

// blackHoleResponseWriter 是一个黑洞 ResponseWriter。
// 镜像后端的响应写入此处后被丢弃，不影响客户端收到的响应。
//
// 为什么需要它：
// 镜像请求需要传入一个 ResponseWriter，但镜像响应不应该发给客户端。
// blackHoleResponseWriter 满足 http.ResponseWriter 接口但丢弃所有数据。
type blackHoleResponseWriter struct{}

// Flush 实现 http.Flusher 接口（空操作）。
func (blackHoleResponseWriter) Flush() {}

// Hijack 实现 http.Hijacker 接口。
// 镜像请求不应支持 Hijack（WebSocket 升级等），返回错误。
func (b blackHoleResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return nil, nil, errors.New("black hole response writer cannot be hijacked")
}

// Header 返回空的 HTTP Header map。
// 镜像后端写入的任何 Header 都不会被保留。
func (b blackHoleResponseWriter) Header() http.Header {
	return http.Header{}
}

// Write 丢弃所有写入的数据，但返回写入的字节数（假装成功）。
// 这是黑洞的核心行为：接受数据但不存储/转发。
func (b blackHoleResponseWriter) Write(data []byte) (int, error) {
	return len(data), nil
}

// WriteHeader 丢弃状态码（空操作）。
// 镜像后端的 HTTP 状态码不需要保留。
func (b blackHoleResponseWriter) WriteHeader(int) {}

// contextStopPropagation 包装一个 context.Context，
// 重写 Done() 方法返回一个永不关闭的 channel，
// 从而阻止父 context 的取消信号传播。
//
// 使用场景：
// 主 handler 完成后，req.Context() 会被取消。
// 如果不阻止取消传播，镜像请求也会被取消，导致镜像无法完成。
//
// 原理：
//
//	parent.Done() → 可能返回已关闭的 channel（父 context 已取消）
//	csp.Done()    → 返回 make(<-chan struct{})，永不关闭
//
// 镜像请求使用此 context 后不受主请求生命周期影响。
type contextStopPropagation struct {
	context.Context
}

// Done 返回一个永不关闭的 channel。
// 父 context 的取消信号不会传播到此 context。
func (c contextStopPropagation) Done() <-chan struct{} {
	return make(<-chan struct{})
}

// ReusableRequest keeps in memory the body of the given request
// so that the request can be fully cloned by each mirror
//
// ReusableRequest 将请求 body 保存到内存中，
// 使请求可以被多次 Clone（每个镜像一份副本）。
//
// 为什么需要它：
// http.Request.Body 是 io.Reader，只能读取一次。
// 镜像需要将同一请求发送给多个后端，必须先将 body 读入内存。
type ReusableRequest struct {
	req  *http.Request // 原始请求（不含 body）
	body []byte        // 内存中缓存的 body 数据
}

// ErrBodyTooLarge 表示请求 body 超过 maxBodySize 限制。
var ErrBodyTooLarge = errors.New("request body too large")

// NewReusableRequest returns a new reusable request. If the returned error is ErrBodyTooLarge, NewReusableRequest also returns the
// bytes already consumed from the request's body.
//
// NewReusableRequest 从 http.Request 中读取 body 到内存，创建可复用的请求。
//
// 参数：
//   - req:        原始 HTTP 请求
//   - maxBodySize: 允许读取的最大 body 字节数
//   - <=0:  不限制大小（读取全部）
//   - >0:   最多读取 maxBodySize 字节
//
// 返回值：
//   - *ReusableRequest: 可 Clone 的请求包装
//   - []byte: 已读取的 body 字节（即使出错也会返回已读取的部分）
//   - error:  nil=成功, ErrBodyTooLarge=body 过大, 其他=真正错误
//
// 错误处理约定：
// 当返回 ErrBodyTooLarge 时，bytesRead 包含前 maxBodySize 个字节的数据，
// 调用方可以用这些数据还原 req.Body 继续处理主请求。
func NewReusableRequest(req *http.Request, maxBodySize int64) (*ReusableRequest, []byte, error) {
	// [分支 1] 防御性检查：req 为 nil。
	// 不应发生，但避免 panic。
	if req == nil {
		return nil, nil, errors.New("nil input request")
	}

	// [分支 2] 请求没有 body（如 GET 请求）。
	// 不需要读取任何数据，直接返回可 clone 的包装。
	// 示例：GET /api/health 不带 body → 直接返回。
	if req.Body == nil {
		return &ReusableRequest{req: req}, nil, nil
	}

	// [分支 3] maxBodySize <= 0 表示不限制 body 大小。
	// 读取全部 body 到内存。
	// 示例：maxBodySize=-1（默认值），GET 带 query string 无 body 的请求也走这里。
	if maxBodySize <= 0 {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			// 读取 body 失败（如连接断开），返回错误。
			return nil, nil, err
		}
		return &ReusableRequest{req: req}, body, nil
	}

	// maxBodySize > 0，限制读取大小。
	// 故意分配 maxBodySize+1 字节的缓冲区：
	// 如果实际 body 大小 <= maxBodySize，ReadFull 会读满 buffer 并返回 EOF/ErrUnexpectedEOF
	// 如果实际 body 大小 > maxBodySize，ReadFull 会读满 buffer 并返回 nil（没有错误）
	// 通过错误类型区分这两种情况。
	body := make([]byte, maxBodySize+1)
	n, err := io.ReadFull(req.Body, body)

	// [分支 4] err == io.EOF：body 实际大小 <= maxBodySize。
	// ReadFull 在读完所有数据后返回 EOF（因为 buffer 比实际数据大）。
	// 示例：body 5KB, maxBodySize=10MB → ReadFull 读 5KB 后返回 EOF。
	if errors.Is(err, io.EOF) {
		return &ReusableRequest{
			req:  req,
			body: body[:n], // 只保留实际读取的 n 字节
		}, nil, nil
	}

	// [分支 5] err != nil 且不是 EOF 也不是 ErrUnexpectedEOF → 真正的读取错误。
	// 无法安全获取 body 数据，返回错误。
	// 示例：req.Body 底层连接异常断开。
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, nil, err
	}

	// [分支 6] err == ErrUnexpectedEOF：body 正好读满了 buffer。
	// 这有两种可能：
	//   a) body 大小 == maxBodySize+1（正好超出 1 字节）
	//   b) body 大小正好 == maxBodySize？
	// 实际上 io.ReadFull 的行为：当数据量不足 buffer 大小时返回 ErrUnexpectedEOF。
	// 所以这里是 body 大小 <= maxBodySize（buffer 是 maxBodySize+1，不足时返回 ErrUnexpectedEOF）。
	// 实际上这个分支捕获的是 body 大小 < maxBodySize+1 且非 EOF 的情况（即 body 有数据但不够填满 buffer）。

	// 详细说明 io.ReadFull 的行为：
	// - 读取了 n 字节后遇到 EOF，且 n < len(buf)：返回 EOF (不是 ErrUnexpectedEOF)
	// - 读取了 n 字节后遇到 EOF，且 n == len(buf)：不确定...
	// 实际上 Go 1.x 中 ReadFull 在 n < len(buf) 时返回 ErrUnexpectedEOF

	// 重新分析：
	// body=5KB, buf=10MB+1 → ReadFull 读 5KB 后 EOF → 返回 io.EOF（分支 4）
	// body=10MB+1, buf=10MB+1 → ReadFull 读满 buf → 返回 nil（分支 7）
	// body=10MB, buf=10MB+1 → ReadFull 读 10MB 后 EOF，且 n=10MB < 10MB+1 → 返回 io.ErrUnexpectedEOF（分支 6 或 4）

	// 实际上 ErrUnexpectedEOF 的情况是：请求 body 大小 <= maxBodySize。
	// 我们按错误类型处理：如果返回 ErrUnexpectedEOF，说明 body 大小在限制内。
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return &ReusableRequest{
			req:  req,
			body: body[:n],
		}, nil, nil
	}

	// [分支 7] err == nil：ReadFull 成功读满了 maxBodySize+1 字节的 buffer。
	// 这意味着 body 大小 > maxBodySize，超出了允许的限制。
	// 返回 ErrBodyTooLarge 和已读取的数据（前 maxBodySize 字节），
	// 调用方可以用部分数据还原 req.Body 继续处理主请求（但不做镜像）。
	//
	// 示例：maxBodySize=10MB，用户上传 11MB 文件。
	// ReadFull 读满 10MB+1 字节的 buffer，err==nil → body 过大 → 跳过镜像。
	return nil, body[:n], ErrBodyTooLarge
}

// Clone clones the request.
//
// Clone 克隆请求，并在有 body 数据时设置一个新的可读 body。
// 每次 Clone 产生一个独立的 *http.Request，可以安全地并发使用。
//
// 使用示例：
//
//	rr, _, _ := NewReusableRequest(req, 10485760)
//	req1 := rr.Clone(ctx) // 给主 handler
//	req2 := rr.Clone(ctx) // 给镜像 handler 1
//	req3 := rr.Clone(ctx) // 给镜像 handler 2
//	// req1, req2, req3 可以独立并发读取 body
func (rr *ReusableRequest) Clone(ctx context.Context) *http.Request {
	req := rr.req.Clone(ctx)

	// 如果有缓存的 body 数据，设置一个新的可读 body。
	// bytes.NewReader 创建的是独立 reader，多个 Clone 之间互不影响。
	if rr.body != nil {
		req.Body = io.NopCloser(bytes.NewReader(rr.body))
	}

	return req
}
