package httpclient

import (
	"bytes"
	"net/http"
	"testing"
	"time"
)

// ==================== 构造器测试 ====================

func TestNewRequest(t *testing.T) {
	r := NewRequest(http.MethodGet)
	if r.Scheme != "http" {
		t.Errorf("Scheme = %q, want %q", r.Scheme, "http")
	}
	if r.Method != http.MethodGet {
		t.Errorf("Method = %q, want %q", r.Method, http.MethodGet)
	}
	if r.TimeoutSec != 120 {
		t.Errorf("TimeoutSec = %v, want %v", r.TimeoutSec, 120)
	}
	if r.QueryParams == nil {
		t.Error("QueryParams should not be nil")
	}
	if r.RequestHeaders == nil {
		t.Error("RequestHeaders should not be nil")
	}

	r2 := NewRequest(http.MethodPost)
	if r2.Method != http.MethodPost {
		t.Errorf("Method = %q, want %q", r2.Method, http.MethodPost)
	}
}

func TestNewGetRequest(t *testing.T) {
	r := NewGetRequest()
	if r.Method != http.MethodGet {
		t.Errorf("Method = %q, want %q", r.Method, http.MethodGet)
	}
}

func TestNewPostRequest(t *testing.T) {
	r := NewPostRequest()
	if r.Method != http.MethodPost {
		t.Errorf("Method = %q, want %q", r.Method, http.MethodPost)
	}
}

// ==================== Bit 操作测试 ====================

func TestBitOperations(t *testing.T) {
	tests := []struct {
		name string
		fn   func(uint64, uint) uint64
		n    uint64
		i    uint
		want uint64
	}{
		{name: "getBit zero", fn: getBit, n: 0, i: 0, want: 0},
		{name: "getBit set", fn: getBit, n: 0b010, i: 1, want: 1},
		{name: "getBit clear", fn: getBit, n: 0b101, i: 1, want: 0},
		{name: "setBit zero", fn: setBit, n: 0, i: 0, want: 0b001},
		{name: "setBit idempotent", fn: setBit, n: 0b001, i: 0, want: 0b001},
		{name: "clearBit", fn: clearBit, n: 0b111, i: 0, want: 0b110},
		{name: "clearBit already cleared", fn: clearBit, n: 0b110, i: 0, want: 0b110},
		{name: "toggleBit 0->1", fn: toggleBit, n: 0b000, i: 2, want: 0b100},
		{name: "toggleBit 1->0", fn: toggleBit, n: 0b100, i: 2, want: 0b000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.fn(tt.n, tt.i)
			if got != tt.want {
				t.Errorf("%s(%d, %d) = %d, want %d", tt.name, tt.n, tt.i, got, tt.want)
			}
		})
	}
}

// ==================== Lock 机制测试 ====================

func TestLockPort(t *testing.T) {
	r := NewGetRequest()
	if r.IsLockPort() {
		t.Error("port should not be locked initially")
	}
	r.LockPort()
	if !r.IsLockPort() {
		t.Error("port should be locked after LockPort()")
	}
}

func TestLockIp(t *testing.T) {
	r := NewGetRequest()
	if r.IsLockIp() {
		t.Error("ip should not be locked initially")
	}
	r.LockIp()
	if !r.IsLockIp() {
		t.Error("ip should be locked after LockIp()")
	}
}

func TestLockUrl(t *testing.T) {
	r := NewGetRequest()
	if r.IsLockUrl() {
		t.Error("url should not be locked initially")
	}
	r.LockUrl()
	if !r.IsLockUrl() {
		t.Error("url should be locked after LockUrl()")
	}
}

func TestMultipleLocks(t *testing.T) {
	r := NewGetRequest()
	r.LockPort().LockIp().LockUrl()
	if !r.IsLockPort() || !r.IsLockIp() || !r.IsLockUrl() {
		t.Error("all locks should be set")
	}
	if r.IsLockPort() && r.IsLockIp() && !r.IsLockUrl() {
		t.Error("individual locks should be independent")
	}
}

// ==================== Builder 方法测试 ====================

func TestWithIp(t *testing.T) {
	r := NewGetRequest().WithIp("192.168.1.1")
	if r.Ip != "192.168.1.1" {
		t.Errorf("Ip = %q, want %q", r.Ip, "192.168.1.1")
	}
	// 多次调用覆盖
	r.WithIp("10.0.0.1")
	if r.Ip != "10.0.0.1" {
		t.Errorf("Ip after override = %q, want %q", r.Ip, "10.0.0.1")
	}
}

func TestWithPort(t *testing.T) {
	r := NewGetRequest().WithPort(8080)
	if r.Port != 8080 {
		t.Errorf("Port = %d, want %d", r.Port, 8080)
	}
}

func TestWithUrl(t *testing.T) {
	// 带 / 前缀
	r := NewGetRequest().WithUrl("/api/v1/users")
	if r.Url != "/api/v1/users" {
		t.Errorf("Url = %q, want %q", r.Url, "/api/v1/users")
	}

	// 不带 / 前缀，自动补充
	r2 := NewGetRequest().WithUrl("api/v1/users")
	if r2.Url != "/api/v1/users" {
		t.Errorf("Url = %q, want %q", r2.Url, "/api/v1/users")
	}
}

func TestWithUrlPrefix(t *testing.T) {
	r := NewGetRequest().WithUrlPrefix("/api/v1")
	if r.UrlPrefix != "/api/v1" {
		t.Errorf("UrlPrefix = %q, want %q", r.UrlPrefix, "/api/v1")
	}
}

func TestClearUrlPrefix(t *testing.T) {
	r := NewGetRequest().WithUrlPrefix("/api/v1").ClearUrlPrefix()
	if r.UrlPrefix != "" {
		t.Errorf("UrlPrefix = %q, want %q", r.UrlPrefix, "")
	}
}

func TestWithQueryParam(t *testing.T) {
	r := NewGetRequest().WithQueryParam("key1", "val1").WithQueryParam("key2", "val2")
	if r.QueryParams.Get("key1") != "val1" {
		t.Errorf("key1 = %q, want %q", r.QueryParams.Get("key1"), "val1")
	}
	if r.QueryParams.Get("key2") != "val2" {
		t.Errorf("key2 = %q, want %q", r.QueryParams.Get("key2"), "val2")
	}
	// 同 key 多次添加
	r.WithQueryParam("key1", "val3")
	vals := r.QueryParams["key1"]
	if len(vals) != 2 || vals[0] != "val1" || vals[1] != "val3" {
		t.Errorf("key1 values = %v, want [val1 val3]", vals)
	}
}

func TestReplaceQueryParam(t *testing.T) {
	r := NewGetRequest().WithQueryParam("key1", "val1")
	r.ReplaceQueryParam("key1", "newval")
	if r.QueryParams.Get("key1") != "newval" {
		t.Errorf("key1 = %q, want %q", r.QueryParams.Get("key1"), "newval")
	}
	// 替换不存在的 key 即添加
	r.ReplaceQueryParam("key2", "val2")
	if r.QueryParams.Get("key2") != "val2" {
		t.Errorf("key2 = %q, want %q", r.QueryParams.Get("key2"), "val2")
	}
}

func TestWithHeader(t *testing.T) {
	r := NewGetRequest().WithHeader("X-Custom", "val1").WithHeader("X-Custom", "val2")
	vals := r.RequestHeaders["X-Custom"]
	if len(vals) != 2 || vals[0] != "val1" || vals[1] != "val2" {
		t.Errorf("X-Custom = %v, want [val1 val2]", vals)
	}
}

func TestReplaceHeader(t *testing.T) {
	r := NewGetRequest().WithHeader("X-Custom", "val1")
	r.ReplaceHeader("X-Custom", "newval")
	if r.RequestHeaders.Get("X-Custom") != "newval" {
		t.Errorf("X-Custom = %q, want %q", r.RequestHeaders.Get("X-Custom"), "newval")
	}
}

func TestWithMethod(t *testing.T) {
	r := NewGetRequest().WithMethod(http.MethodPut)
	if r.Method != http.MethodPut {
		t.Errorf("Method = %q, want %q", r.Method, http.MethodPut)
	}
}

func TestWithScheme(t *testing.T) {
	r := NewGetRequest().WithScheme("https")
	if r.Scheme != "https" {
		t.Errorf("Scheme = %q, want %q", r.Scheme, "https")
	}
}

func TestGetScheme(t *testing.T) {
	r := NewGetRequest()
	if r.GetScheme() != "http" {
		t.Errorf("Scheme = %q, want %q", r.GetScheme(), "http")
	}
	r.WithScheme("https")
	if r.GetScheme() != "https" {
		t.Errorf("Scheme = %q, want %q", r.GetScheme(), "https")
	}
}

func TestWithTimeout(t *testing.T) {
	r := NewGetRequest().WithTimeout(30 * time.Second)
	if r.TimeoutSec != 30*time.Second {
		t.Errorf("TimeoutSec = %v, want %v", r.TimeoutSec, 30*time.Second)
	}
}

// ==================== WithBody 测试 ====================

func TestWithBodyBytes(t *testing.T) {
	body := []byte(`{"name":"test"}`)
	r := NewPostRequest().WithBody(body)
	got, err := r.GetBodyReader()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.Equal(got, body) {
		t.Errorf("body = %s, want %s", got, body)
	}
}

func TestWithBodyString(t *testing.T) {
	r := NewPostRequest().WithBody("plain text body")
	got, err := r.GetBodyReader()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != "plain text body" {
		t.Errorf("body = %q, want %q", got, "plain text body")
	}
}

func TestWithBodyIntSlice(t *testing.T) {
	r := NewPostRequest().WithBody([]int{1, 2, 3})
	got, err := r.GetBodyReader()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != "[1,2,3]" {
		t.Errorf("body = %q, want %q", got, "[1,2,3]")
	}
}

func TestWithBodyMap(t *testing.T) {
	r := NewPostRequest().WithBody(map[string]interface{}{"name": "test"})
	got, err := r.GetBodyReader()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != `{"name":"test"}` {
		t.Errorf("body = %q, want %q", got, `{"name":"test"}`)
	}
}

func TestWithBodySlice(t *testing.T) {
	r := NewPostRequest().WithBody([]interface{}{"a", "b", "c"})
	got, err := r.GetBodyReader()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != `["a","b","c"]` {
		t.Errorf("body = %q, want %q", got, `["a","b","c"]`)
	}
}

func TestWithBodyUnsupportedType(t *testing.T) {
	r := NewPostRequest().WithBody(42) // int 不在支持列表中
	if r.Error == nil {
		t.Error("expected error for unsupported type")
	}
}

func TestWithBodyNilBodyBytes(t *testing.T) {
	r := NewGetRequest()
	got, err := r.GetBodyReader()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("body should be empty, got %v", got)
	}
}

// ==================== GetHttpUri 测试 ====================

func TestGetHttpUri(t *testing.T) {
	r := NewGetRequest().WithIp("10.0.0.1").WithPort(8080)
	uri := r.GetHttpUri()
	if uri != "http://10.0.0.1:8080" {
		t.Errorf("uri = %q, want %q", uri, "http://10.0.0.1:8080")
	}
}

func TestGetHttpUriNoIp(t *testing.T) {
	r := NewGetRequest()
	uri := r.GetHttpUri()
	if uri != "" {
		t.Errorf("uri should be empty, got %q", uri)
	}
}

func TestGetHttpUriHttps(t *testing.T) {
	r := NewGetRequest().WithIp("10.0.0.1").WithPort(8443).WithScheme("https")
	uri := r.GetHttpUri()
	if uri != "https://10.0.0.1:8443" {
		t.Errorf("uri = %q, want %q", uri, "https://10.0.0.1:8443")
	}
}

// ==================== GetHttpFullUri 测试 ====================

func TestGetHttpFullUri(t *testing.T) {
	r := NewGetRequest().
		WithIp("10.0.0.1").
		WithPort(8080).
		WithUrl("/api/v1/users").
		WithQueryParam("page", "1").
		WithQueryParam("size", "10")

	uri := r.GetHttpFullUri()
	// url.Values.Encode() 按 key 字母序排序
	if uri != "http://10.0.0.1:8080/api/v1/users?page=1&size=10" {
		t.Errorf("uri = %q, want %q", uri, "http://10.0.0.1:8080/api/v1/users?page=1&size=10")
	}
}

func TestGetHttpFullUriNoIp(t *testing.T) {
	r := NewGetRequest().WithUrl("/api")
	uri := r.GetHttpFullUri()
	if uri != "" {
		t.Errorf("uri should be empty, got %q", uri)
	}
}

func TestGetHttpFullUriWithPrefix(t *testing.T) {
	r := NewGetRequest().
		WithIp("10.0.0.1").
		WithPort(8080).
		WithUrl("/users").
		WithUrlPrefix("/api/v1")

	uri := r.GetHttpFullUri()
	if uri != "http://10.0.0.1:8080/api/v1/users" {
		t.Errorf("uri = %q, want %q", uri, "http://10.0.0.1:8080/api/v1/users")
	}
}

func TestGetHttpFullUriTrailingSlash(t *testing.T) {
	r := NewGetRequest().
		WithIp("10.0.0.1").
		WithPort(8080).
		WithUrl("/api/v1/users/")

	uri := r.GetHttpFullUri()
	if uri != "http://10.0.0.1:8080/api/v1/users" {
		t.Errorf("uri = %q, want %q", uri, "http://10.0.0.1:8080/api/v1/users")
	}
}

// ==================== Clone 测试 ====================

func TestCloneNil(t *testing.T) {
	var r *RequestData
	cp := r.Clone()
	if cp != nil {
		t.Error("Clone of nil should return nil")
	}
}

func TestClone(t *testing.T) {
	r := NewPostRequest().
		WithIp("10.0.0.1").
		WithPort(8080).
		WithUrl("/api").
		WithQueryParam("q", "v").
		WithHeader("X-Test", "testval").
		WithBody([]byte("test body"))

	cp := r.Clone()

	// 值相等
	if cp.Ip != r.Ip || cp.Port != r.Port || cp.Url != r.Url {
		t.Error("basic fields should be equal")
	}
	if cp.QueryParams.Get("q") != r.QueryParams.Get("q") {
		t.Error("QueryParams should be equal")
	}
	if cp.RequestHeaders.Get("X-Test") != r.RequestHeaders.Get("X-Test") {
		t.Error("RequestHeaders should be equal")
	}
	if !bytes.Equal(cp.RequestBody, r.RequestBody) {
		t.Error("RequestBody should be equal")
	}

	// 修改原始值不影响副本（深拷贝）
	r.QueryParams.Set("q", "modified")
	if cp.QueryParams.Get("q") != "v" {
		t.Error("clone's QueryParams should not be affected by original changes")
	}

	r.RequestHeaders.Set("X-Test", "modified")
	if cp.RequestHeaders.Get("X-Test") != "testval" {
		t.Error("clone's RequestHeaders should not be affected by original changes")
	}

	r.RequestBody[0] = 'X'
	if cp.RequestBody[0] != 't' {
		t.Error("clone's RequestBody should not be affected by original changes")
	}
}

func TestCloneNilMaps(t *testing.T) {
	r := NewGetRequest()
	r.QueryParams = nil
	r.RequestHeaders = nil
	r.RequestBody = nil
	r.Ip = "10.0.0.1"

	cp := r.Clone()
	if cp.Ip != "10.0.0.1" {
		t.Error("Ip should be cloned")
	}
	if cp.QueryParams != nil {
		t.Error("nil QueryParams should remain nil")
	}
	if cp.RequestHeaders == nil {
		t.Error("nil RequestHeaders should be initialized to empty map")
	}
	if cp.RequestBody != nil {
		t.Error("nil RequestBody should remain nil")
	}
}

// ==================== CreateRequest 测试 ====================

func TestCreateRequest(t *testing.T) {
	r := NewPostRequest().
		WithIp("10.0.0.1").
		WithPort(8080).
		WithUrl("/api/v1/data").
		WithHeader("Content-Type", "application/json").
		WithBody(map[string]interface{}{"msg": "hello"})

	req, err := r.CreateRequest()
	if err != nil {
		t.Fatalf("CreateRequest failed: %v", err)
	}

	if req.Method != http.MethodPost {
		t.Errorf("Method = %q, want %q", req.Method, http.MethodPost)
	}
	if req.URL.String() != "http://10.0.0.1:8080/api/v1/data" {
		t.Errorf("URL = %q, want %q", req.URL.String(), "http://10.0.0.1:8080/api/v1/data")
	}
	if req.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Content-Type = %q, want %q", req.Header.Get("Content-Type"), "application/json")
	}
	if req.Header.Get("fromNmq") != "true" {
		t.Errorf("fromNmq = %q, want %q", req.Header.Get("fromNmq"), "true")
	}
}

func TestCreateRequestNoIp(t *testing.T) {
	r := NewGetRequest().WithUrl("/api")
	_, err := r.CreateRequest()
	if err == nil {
		t.Error("expected error for missing IP")
	}
}

func TestCreateRequestBodyError(t *testing.T) {
	r := NewPostRequest().
		WithIp("10.0.0.1").
		WithPort(8080).
		WithUrl("/api").
		WithBody(42) // unsupported type

	_, err := r.CreateRequest()
	if err == nil {
		t.Error("expected body error to propagate")
	}
}

// ==================== 链式调用测试 ====================

func TestFluentChain(t *testing.T) {
	r := NewGetRequest().
		WithIp("192.168.1.100").
		WithPort(9090).
		WithScheme("https").
		WithUrl("/health").
		WithQueryParam("format", "json").
		WithHeader("Authorization", "Bearer token123").
		WithTimeout(60 * time.Second)

	if r.Ip != "192.168.1.100" {
		t.Errorf("Ip = %q", r.Ip)
	}
	if r.Scheme != "https" {
		t.Errorf("Scheme = %q", r.Scheme)
	}
	if r.TimeoutSec != 60*time.Second {
		t.Errorf("TimeoutSec = %v", r.TimeoutSec)
	}
	uri := r.GetHttpFullUri()
	if uri != "https://192.168.1.100:9090/health?format=json" {
		t.Errorf("uri = %q, want %q", uri, "https://192.168.1.100:9090/health?format=json")
	}
}
