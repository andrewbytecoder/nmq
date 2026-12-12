// Package httpclient_test provides unit tests for the httpclient package
package httpclient

import (
	"net/http"
	"testing"

	"google.golang.org/grpc/codes"
)

// TestGRPCCodeFromStatus 测试 HTTP 状态码到 gRPC 状态码的转换
func TestGRPCCodeFromStatus(t *testing.T) {
	tests := []struct {
		name     string
		httpCode int
		expected codes.Code
	}{
		{
			name:     "OK",
			httpCode: http.StatusOK,
			expected: codes.OK,
		},
		{
			name:     "BadRequest",
			httpCode: http.StatusBadRequest,
			expected: codes.InvalidArgument,
		},
		{
			name:     "Unauthorized",
			httpCode: http.StatusUnauthorized,
			expected: codes.Unauthenticated,
		},
		{
			name:     "Forbidden",
			httpCode: http.StatusForbidden,
			expected: codes.PermissionDenied,
		},
		{
			name:     "NotFound",
			httpCode: http.StatusNotFound,
			expected: codes.NotFound,
		},
		{
			name:     "Conflict",
			httpCode: http.StatusConflict,
			expected: codes.Aborted,
		},
		{
			name:     "TooManyRequests",
			httpCode: http.StatusTooManyRequests,
			expected: codes.ResourceExhausted,
		},
		{
			name:     "InternalServerError",
			httpCode: http.StatusInternalServerError,
			expected: codes.Internal,
		},
		{
			name:     "NotImplemented",
			httpCode: http.StatusNotImplemented,
			expected: codes.Unimplemented,
		},
		{
			name:     "ServiceUnavailable",
			httpCode: http.StatusServiceUnavailable,
			expected: codes.Unavailable,
		},
		{
			name:     "GatewayTimeout",
			httpCode: http.StatusGatewayTimeout,
			expected: codes.DeadlineExceeded,
		},
		{
			name:     "ClientClosed",
			httpCode: StatusClientClosed,
			expected: codes.Canceled,
		},
		{
			name:     "UnknownCode",
			httpCode: 999,
			expected: codes.Unknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GRPCCodeFromStatus(tt.httpCode)
			if result != tt.expected {
				t.Errorf("GRPCCodeFromStatus(%d) = %v, want %v", tt.httpCode, result, tt.expected)
			}
		})
	}
}

// TestStatusFromGRPCCode 测试 gRPC 状态码到 HTTP 状态码的转换
func TestStatusFromGRPCCode(t *testing.T) {
	tests := []struct {
		name     string
		grpcCode codes.Code
		expected int
	}{
		{
			name:     "OK",
			grpcCode: codes.OK,
			expected: http.StatusOK,
		},
		{
			name:     "Canceled",
			grpcCode: codes.Canceled,
			expected: StatusClientClosed,
		},
		{
			name:     "Unknown",
			grpcCode: codes.Unknown,
			expected: http.StatusInternalServerError,
		},
		{
			name:     "InvalidArgument",
			grpcCode: codes.InvalidArgument,
			expected: http.StatusBadRequest,
		},
		{
			name:     "DeadlineExceeded",
			grpcCode: codes.DeadlineExceeded,
			expected: http.StatusGatewayTimeout,
		},
		{
			name:     "NotFound",
			grpcCode: codes.NotFound,
			expected: http.StatusNotFound,
		},
		{
			name:     "AlreadyExists",
			grpcCode: codes.AlreadyExists,
			expected: http.StatusConflict,
		},
		{
			name:     "PermissionDenied",
			grpcCode: codes.PermissionDenied,
			expected: http.StatusForbidden,
		},
		{
			name:     "Unauthenticated",
			grpcCode: codes.Unauthenticated,
			expected: http.StatusUnauthorized,
		},
		{
			name:     "ResourceExhausted",
			grpcCode: codes.ResourceExhausted,
			expected: http.StatusTooManyRequests,
		},
		{
			name:     "FailedPrecondition",
			grpcCode: codes.FailedPrecondition,
			expected: http.StatusBadRequest,
		},
		{
			name:     "Aborted",
			grpcCode: codes.Aborted,
			expected: http.StatusConflict,
		},
		{
			name:     "OutOfRange",
			grpcCode: codes.OutOfRange,
			expected: http.StatusBadRequest,
		},
		{
			name:     "Unimplemented",
			grpcCode: codes.Unimplemented,
			expected: http.StatusNotImplemented,
		},
		{
			name:     "Internal",
			grpcCode: codes.Internal,
			expected: http.StatusInternalServerError,
		},
		{
			name:     "Unavailable",
			grpcCode: codes.Unavailable,
			expected: http.StatusServiceUnavailable,
		},
		{
			name:     "DataLoss",
			grpcCode: codes.DataLoss,
			expected: http.StatusInternalServerError,
		},
		{
			name:     "DefaultCase",
			grpcCode: codes.Code(999), // An unknown code
			expected: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := StatusFromGRPCCode(tt.grpcCode)
			if result != tt.expected {
				t.Errorf("StatusFromGRPCCode(%v) = %d, want %d", tt.grpcCode, result, tt.expected)
			}
		})
	}
}

// TestBidirectionalConversion 测试双向转换的一致性
func TestBidirectionalConversion(t *testing.T) {
	// 测试可以直接双向映射的状态码
	bidirectionalCodes := []int{
		http.StatusOK,
		http.StatusUnauthorized,
		http.StatusForbidden,
		http.StatusNotFound,
		http.StatusConflict,
		http.StatusTooManyRequests,
		http.StatusInternalServerError,
		http.StatusNotImplemented,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout,
		StatusClientClosed,
	}

	for _, code := range bidirectionalCodes {
		grpcCode := GRPCCodeFromStatus(code)
		backToHTTP := StatusFromGRPCCode(grpcCode)
		if backToHTTP != code {
			t.Errorf("Bidirectional conversion failed for HTTP code %d: got %d after round trip", code, backToHTTP)
		}
	}
}
