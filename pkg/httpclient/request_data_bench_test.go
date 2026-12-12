package httpclient

import (
	"net/http"
	"testing"
	"time"
)

// ==================== Bit 操作 Benchmark ====================

func BenchmarkGetBit(b *testing.B) {
	for i := 0; i < b.N; i++ {
		getBit(0b101, 2)
	}
}

func BenchmarkSetBit(b *testing.B) {
	for i := 0; i < b.N; i++ {
		setBit(0, 2)
	}
}

func BenchmarkClearBit(b *testing.B) {
	for i := 0; i < b.N; i++ {
		clearBit(0b111, 0)
	}
}

func BenchmarkToggleBit(b *testing.B) {
	for i := 0; i < b.N; i++ {
		toggleBit(0b100, 2)
	}
}

// ==================== NewRequest Benchmark ====================

func BenchmarkNewRequest(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewRequest(http.MethodGet)
	}
}

func BenchmarkNewGetRequest(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewGetRequest()
	}
}

// ==================== Clone Benchmark ====================

func BenchmarkClone_Simple(b *testing.B) {
	r := NewGetRequest().WithIp("10.0.0.1")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = r.Clone()
	}
}

func BenchmarkClone_Full(b *testing.B) {
	r := NewPostRequest().
		WithIp("10.0.0.1").
		WithPort(8080).
		WithUrl("/api/v1/data").
		WithQueryParam("page", "1").
		WithQueryParam("size", "20").
		WithHeader("Authorization", "Bearer xyz").
		WithHeader("Content-Type", "application/json").
		WithBody(map[string]interface{}{"key": "value"})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = r.Clone()
	}
}

func BenchmarkClone_LargeBody(b *testing.B) {
	body := make([]byte, 10*1024) // 10KB
	for k := range body {
		body[k] = byte(k % 256)
	}
	r := NewPostRequest().WithBody(body)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = r.Clone()
	}
}

// ==================== GetHttpFullUri Benchmark ====================

func BenchmarkGetHttpFullUri_Simple(b *testing.B) {
	r := NewGetRequest().
		WithIp("10.0.0.1").
		WithPort(8080).
		WithUrl("/health")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = r.GetHttpFullUri()
	}
}

func BenchmarkGetHttpFullUri_WithQueryParams(b *testing.B) {
	r := NewGetRequest().
		WithIp("10.0.0.1").
		WithPort(8080).
		WithUrl("/api/v1/data").
		WithQueryParam("page", "1").
		WithQueryParam("size", "20").
		WithQueryParam("filter", "active").
		WithQueryParam("sort", "name").
		WithQueryParam("order", "asc")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = r.GetHttpFullUri()
	}
}

func BenchmarkGetHttpFullUri_WithPrefix(b *testing.B) {
	r := NewGetRequest().
		WithIp("10.0.0.1").
		WithPort(8080).
		WithUrl("/users").
		WithUrlPrefix("/api/v1")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = r.GetHttpFullUri()
	}
}

// ==================== WithBody Benchmark ====================

func BenchmarkWithBody_Bytes(b *testing.B) {
	body := []byte(`{"name":"test","count":42}`)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := NewPostRequest()
		r.WithBody(body)
	}
}

func BenchmarkWithBody_String(b *testing.B) {
	body := `{"name":"test","count":42}`
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := NewPostRequest()
		r.WithBody(body)
	}
}

func BenchmarkWithBody_Map(b *testing.B) {
	body := map[string]interface{}{"name": "test", "count": 42}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := NewPostRequest()
		r.WithBody(body)
	}
}

func BenchmarkWithBody_IntSlice(b *testing.B) {
	body := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := NewPostRequest()
		r.WithBody(body)
	}
}

func BenchmarkWithBody_LargeMap(b *testing.B) {
	body := make(map[string]interface{})
	for i := 0; i < 100; i++ {
		body[string(rune('a'+i%26))+string(rune('0'+i/26))] = i
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := NewPostRequest()
		r.WithBody(body)
	}
}

// ==================== CreateRequest Benchmark ====================

func BenchmarkCreateRequest(b *testing.B) {
	r := NewPostRequest().
		WithIp("10.0.0.1").
		WithPort(8080).
		WithUrl("/api/v1/data").
		WithHeader("Content-Type", "application/json").
		WithBody([]byte(`{"msg":"hello"}`))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = r.CreateRequest()
	}
}

// ==================== 链式调用 Benchmark ====================

func BenchmarkFluentBuild(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = NewGetRequest().
			WithIp("10.0.0.1").
			WithPort(8080).
			WithScheme("https").
			WithUrl("/api/v1/users").
			WithQueryParam("page", "1").
			WithQueryParam("size", "20").
			WithHeader("Authorization", "Bearer xyz").
			WithHeader("Content-Type", "application/json").
			WithTimeout(30 * time.Second).
			WithBody([]byte(`{}`))
	}
}

// ==================== Append header vs set header Benchmark ====================

func BenchmarkWithHeader(b *testing.B) {
	for i := 0; i < b.N; i++ {
		r := NewGetRequest()
		r.WithHeader("X-Custom", "value")
	}
}

func BenchmarkReplaceHeader(b *testing.B) {
	for i := 0; i < b.N; i++ {
		r := NewGetRequest()
		r.ReplaceHeader("X-Custom", "value")
	}
}
