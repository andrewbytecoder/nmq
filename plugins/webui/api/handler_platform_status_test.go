package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andrewbytecoder/nmq/interfaces/dpcore"
)

type platformStatusProviderStub struct {
	status dpcore.PlatformInstallStatus
	err    error
}

func (s platformStatusProviderStub) GetPlatformInstallStatus() (dpcore.PlatformInstallStatus, error) {
	return s.status, s.err
}

func TestPlatformInstallStatusAPI(t *testing.T) {
	want := dpcore.PlatformInstallStatus{
		Kubernetes: dpcore.PlatformInstallComponentStatus{
			Component: "kubernetes", Status: dpcore.PlatformInstallStatusRunning,
			Progress: 65, OverallProgress: 15, Detail: "install control plane", UpdatedAt: 1234,
		},
		Harbor: dpcore.PlatformInstallComponentStatus{
			Component: "harbor", Status: dpcore.PlatformInstallStatusNotInstalled,
		},
	}
	server, err := NewServer(Config{PlatformStatusProvider: platformStatusProviderStub{status: want}})
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/platform/install-status", nil)
	server.engine.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status code = %d, body = %s", response.Code, response.Body.String())
	}

	var got dpcore.PlatformInstallStatus
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Kubernetes.Status != want.Kubernetes.Status || got.Kubernetes.Progress != want.Kubernetes.Progress ||
		got.Kubernetes.OverallProgress != want.Kubernetes.OverallProgress {
		t.Fatalf("Kubernetes response = %+v", got.Kubernetes)
	}
}

func TestPlatformInstallStatusAPIUnavailable(t *testing.T) {
	server, err := NewServer(Config{})
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	response := httptest.NewRecorder()
	server.engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/platform/install-status", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status code = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}
