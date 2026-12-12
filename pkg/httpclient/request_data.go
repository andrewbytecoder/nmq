// Package httpclient provides a fluent builder API for constructing HTTP requests,
// including request data modelling, URL assembly, and lock-based field protection.
package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"reflect"
	"strings"
	"time"
)

// RequestData 表示请求数据的结构体
// @Description 包含请求的方法、IP地址、URL、查询参数、请求头、请求体和超时时间等信息
type RequestData struct {
	// ctx 请求上下文，用于控制请求的生命周期（超时、取消等），默认为 context.Background()
	ctx context.Context
	// Scheme 请求的类型，如： http, https，默认http
	Scheme string `json:"requestType"`
	// Method 表示HTTP请求的方法，如GET、POST等
	Method string `json:"method"`
	// Ip 表示请求的目标IP地址
	Ip string `json:"ip"`
	// Port 表示请求目标的端口信息
	Port uint `json:"port"`
	// Url 表示请求的URL路径，约定以 / 开头
	Url string `json:"url"`
	// UrlPrefix 添加访问前缀
	UrlPrefix string `json:"urlPrefix"`
	// PathParams 表示请求的路径参数
	PathParams []string `json:"pathParams"`
	// QueryParams 表示请求的查询参数
	QueryParams url.Values `json:"queryParams"`
	// RequestHeaders 表示请求的HTTP头
	RequestHeaders http.Header `json:"requestHeaders"`
	// RequestBody 表示请求的主体内容
	RequestBody []byte `json:"requestBody"`
	// TimeoutSec 表示请求的超时时间
	TimeoutSec time.Duration `json:"timeoutSec"`
	// Error 表示执行序列化步骤过程中出现了严重错误
	Error error `json:"error"`
	// Lock 标记锁，用来标记一些不能进行修改的内容
	Lock uint64 `json:"lock"`
}

// Clone returns a deep copy of RequestData.
// It is required when the same RequestData is sent concurrently to multiple IDCs.
func (r *RequestData) Clone() *RequestData {
	if r == nil {
		return nil
	}
	cp := *r
	if r.QueryParams != nil {
		cp.QueryParams = make(url.Values, len(r.QueryParams))
		for k, vs := range r.QueryParams {
			cpVs := make([]string, len(vs))
			copy(cpVs, vs)
			cp.QueryParams[k] = cpVs
		}
	}
	if r.RequestHeaders != nil {
		cp.RequestHeaders = r.RequestHeaders.Clone()
	} else {
		cp.RequestHeaders = make(http.Header)
	}
	if r.RequestBody != nil {
		cp.RequestBody = append([]byte(nil), r.RequestBody...)
	}
	return &cp
}

const (
	// LockPort 锁定 Port 字段的位索引
	LockPort uint = 0
	// LockIp 锁定 Ip 字段的位索引
	LockIp = 1
	// LockUrl 锁定 Url 字段的位索引
	LockUrl = 2
)

// getBit 获取 Lock 值第 i 位的值（0 或 1）
func getBit(n uint64, i uint) uint64 {
	return (n >> i) & 1
}

// setBit 将 Lock 值的第 i 位设置为 1
func setBit(n uint64, i uint) uint64 {
	return n | (1 << i)
}

// clearBit 将 Lock 值的第 i 位清除为 0
func clearBit(n uint64, i uint) uint64 {
	return n &^ (1 << i)
}

// toggleBit 翻转 Lock 值的第 i 位
func toggleBit(n uint64, i uint) uint64 {
	return n ^ (1 << i)
}

// NewGetRequest 创建GET请求默认配置
func NewGetRequest() *RequestData {
	return NewRequest(http.MethodGet)
}

func NewDeleteRequest() *RequestData {
	return NewRequest(http.MethodDelete)
}

// NewPutRequest 创建GET请求默认配置
func NewPutRequest() *RequestData {
	return NewRequest(http.MethodPut)
}

// NewPostRequest 创建POST请求默认配置
func NewPostRequest() *RequestData {
	return NewRequest(http.MethodPost)
}

// NewRequest 创建一个新的请求配置
func NewRequest(method string) *RequestData {
	return &RequestData{
		Scheme:         "http",
		Method:         method,
		Url:            "",
		QueryParams:    url.Values{},
		RequestBody:    nil,
		RequestHeaders: make(http.Header),
		TimeoutSec:     120,
	}
}

// GetHttpUri 获取请求的基础HTTP URI
func (r *RequestData) GetHttpUri() string {

	if r.Ip == "" {
		return ""
	}
	if r.Port == 0 {
		return ""
	}
	u := url.URL{
		Scheme: r.Scheme,
		Host:   fmt.Sprintf("%s:%d", r.Ip, r.Port),
	}

	return u.String()
}

// GetHttpFullUri 获取请求的完整HTTP URI
func (r *RequestData) GetHttpFullUri() string {
	if r.Ip == "" || r.Port == 0 {
		return ""
	}

	if r.UrlPrefix != "" {
		r.Url = path.Join(r.UrlPrefix, r.Url)
	}

	// 拼接路径参数
	if r.PathParams != nil {
		pathParam := path.Join(r.PathParams...)
		r.Url = path.Join(r.Url, pathParam)
	}

	// 构造URL数据
	u := url.URL{
		Scheme:   r.Scheme,
		Host:     fmt.Sprintf("%s:%d", r.Ip, r.Port),
		Path:     strings.TrimSuffix(r.Url, "/"),
		RawQuery: r.QueryParams.Encode(),
	}

	return u.String()
}

// WithIp 设置请求的目标IP地址
func (r *RequestData) WithIp(ip string) *RequestData {
	// 多次调用会覆盖上次调用的结果
	r.Ip = ip
	return r
}

// WithPort 设置请求的目标端口号
func (r *RequestData) WithPort(port uint) *RequestData {
	r.Port = port
	return r
}

// WithCtx 设置请求的上下文，用于控制超时和取消
func (r *RequestData) WithCtx(ctx context.Context) *RequestData {
	r.ctx = ctx
	return r
}

// WithUrl 设置请求的URL路径
func (r *RequestData) WithUrl(url string) *RequestData {
	if strings.HasPrefix(url, "/") {
		r.Url = url
	} else {
		r.Url = "/" + url
	}
	return r
}

// WithPathParam 替换 URL 中的 :paramName 路径参数占位符。
// 例如: URL 为 "/v1/serviceinfo/:productname"，调用 WithPathParam("productname", "myapp")
// 结果: "/v1/serviceinfo/myapp"
func (r *RequestData) WithPathParam(key, value string) *RequestData {
	r.Url = strings.ReplaceAll(r.Url, ":"+key, value)
	return r
}

// WithPathParams 直接占位，注意顺序，必须和 url 中的顺序一致
func (r *RequestData) WithPathParams(params ...string) *RequestData {
	r.PathParams = append(r.PathParams, params...)
	return r
}

// WithUrlPrefix 添加URL前缀
func (r *RequestData) WithUrlPrefix(prefix string) *RequestData {
	r.UrlPrefix = prefix
	return r
}

// ClearUrlPrefix 清除之前设置的 URL 前缀
func (r *RequestData) ClearUrlPrefix() *RequestData {
	r.UrlPrefix = ""
	return r
}

// WithQueryParam 添加请求的查询参数
func (r *RequestData) WithQueryParam(key, value string) *RequestData {
	r.QueryParams.Add(key, value)
	return r
}

// ReplaceQueryParam 替换或添加请求的查询参数
func (r *RequestData) ReplaceQueryParam(key, value string) *RequestData {
	r.QueryParams.Set(key, value)
	return r
}

// WithHeader 添加请求的HTTP头
func (r *RequestData) WithHeader(kye, value string) *RequestData {
	r.RequestHeaders.Add(kye, value)
	return r
}

// ReplaceHeader 替换或添加请求的HTTP头
func (r *RequestData) ReplaceHeader(kye, value string) *RequestData {
	r.RequestHeaders.Set(kye, value)
	return r
}

// WithBody 添加请求体，支持 []byte、string、任意结构体等可序列化类型。
func (r *RequestData) WithBody(body interface{}) *RequestData {
	var bodyBytes []byte
	switch v := body.(type) {
	case []byte:
		bodyBytes = v
	case string:
		bodyBytes = []byte(v)
	case []int:
		// 特殊处理：部分旧调用依赖 []int 序列化，保留显式分支以保证编译兼容
		buff, err := json.Marshal(v)
		if err != nil {
			r.Error = fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyBytes = buff
	default:
		kind := reflect.ValueOf(v).Kind()
		if kind != reflect.Map && kind != reflect.Slice && kind != reflect.Array && kind != reflect.Struct && kind != reflect.Pointer {
			r.Error = fmt.Errorf("unsupported request body type %T", body)
			return r
		}
		buff, err := json.Marshal(v)
		if err != nil {
			r.Error = fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyBytes = buff
	}

	r.RequestBody = bodyBytes
	return r
}

// GetBodyReader 获取请求体的字节表示
func (r *RequestData) GetBodyReader() ([]byte, error) {
	// 允许body为nil
	if r.RequestBody == nil {
		return nil, r.Error
	}

	return append([]byte(nil), r.RequestBody...), r.Error
}

// WithTimeout 设置请求的超时时间
func (r *RequestData) WithTimeout(timeoutSec time.Duration) *RequestData {
	r.TimeoutSec = timeoutSec
	return r
}

// WithMethod 设置请求的HTTP方法
func (r *RequestData) WithMethod(method string) *RequestData {
	r.Method = method
	return r
}

// WithScheme 设置scheme，一般只有https的需要设定
func (r *RequestData) WithScheme(scheme string) *RequestData {
	r.Scheme = scheme
	return r
}

// GetScheme 获取当前指定的scheme
func (r *RequestData) GetScheme() string {
	return r.Scheme
}

// LockPort 锁定port避免后期被发送函数修改
func (r *RequestData) LockPort() *RequestData {
	r.Lock = setBit(r.Lock, LockPort)
	return r
}

// IsLockPort 判断port是否被锁定，锁定之后不允许再修改port
func (r *RequestData) IsLockPort() bool {
	return getBit(r.Lock, LockPort) != 0
}

// LockIp 锁定ip
func (r *RequestData) LockIp() *RequestData {
	r.Lock = setBit(r.Lock, LockIp)
	return r
}

// IsLockIp 判断ip是否被锁定
func (r *RequestData) IsLockIp() bool {
	return getBit(r.Lock, LockIp) != 0
}

// LockUrl 锁定Url
func (r *RequestData) LockUrl() *RequestData {
	r.Lock = setBit(r.Lock, LockUrl)
	return r
}

// IsLockUrl 判断Url是否被锁定，锁定之后必须按照指定的Url进行访问
func (r *RequestData) IsLockUrl() bool {
	return getBit(r.Lock, LockUrl) != 0
}

// CreateRequest 根据 RequestData 配置构造标准库的 *http.Request 对象。
// 要求 Ip 和 Port 均不能为空或零值，否则返回错误。
func (r *RequestData) CreateRequest() (*http.Request, error) {
	// 复制请求头
	// 参数完整性检查
	if r.Ip == "" {
		return nil, errors.New("missing ip parameters")
	}

	if r.Port == 0 {
		return nil, errors.New("missing port parameters")
	}
	// 按照参数 构建完整的 URL
	fullUrl := r.GetHttpFullUri()

	// 如果没有传入系统ctx使用默认的ctx
	if r.ctx == nil {
		r.ctx = context.Background()
	}

	body, err := r.GetBodyReader()
	if err != nil {
		return nil, fmt.Errorf("failed to get request body bytes: %v", err)
	}

	req, err := http.NewRequestWithContext(r.ctx, r.Method, fullUrl, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("request creation failed: %v", err)
	}
	// 设置HTTP请求头
	r.setHeaders(req)
	return req, nil
}

// setHeaders 设置HTTP请求头
func (r *RequestData) setHeaders(req *http.Request) {
	// 暂时使用引用，如果后期支持并发访问这里需要支持clone
	//req.Header = data.RequestHeaders.Clone()
	req.Header = r.RequestHeaders
	req.Header.Set("fromNmq", "true")
}
