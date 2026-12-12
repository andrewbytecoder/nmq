package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andrewbytecoder/nmq/plugins/webui/certificates"
)

type certificateProviderStub struct {
	items []certificates.Info
}

func (p certificateProviderStub) List() ([]certificates.Info, error) {
	return append([]certificates.Info(nil), p.items...), nil
}

func (p certificateProviderStub) Get(name string) (certificates.Info, error) {
	for _, item := range p.items {
		if item.Name == name {
			return item, nil
		}
	}
	return certificates.Info{}, certificates.ErrNotFound
}

func TestCertificateRoutesReturnProviderInventory(t *testing.T) {
	provider := certificateProviderStub{items: []certificates.Info{{
		Name: "server-cert", CommonName: "ncp-dpproxy", Status: "enabled", Resolver: "self-signed",
		NotAfter: "2036-11-26T00:00:00Z", SANs: []string{"localhost", "ncp-dpproxy"},
	}}}
	server, err := NewServer(Config{CertificateProvider: provider})
	if err != nil {
		t.Fatal(err)
	}

	listResponse := httptest.NewRecorder()
	server.engine.ServeHTTP(listResponse, httptest.NewRequest(http.MethodGet, "/api/certificates", nil))
	if listResponse.Code != http.StatusOK {
		t.Fatalf("list status = %d: %s", listResponse.Code, listResponse.Body.String())
	}
	var items []certificates.Info
	if err := json.Unmarshal(listResponse.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Name != "server-cert" {
		t.Fatalf("certificate inventory = %+v", items)
	}

	detailResponse := httptest.NewRecorder()
	server.engine.ServeHTTP(detailResponse, httptest.NewRequest(http.MethodGet, "/api/certificates/server-cert", nil))
	if detailResponse.Code != http.StatusOK {
		t.Fatalf("detail status = %d: %s", detailResponse.Code, detailResponse.Body.String())
	}

	missingResponse := httptest.NewRecorder()
	server.engine.ServeHTTP(missingResponse, httptest.NewRequest(http.MethodGet, "/api/certificates/legacy-admin-cert", nil))
	if missingResponse.Code != http.StatusNotFound {
		t.Fatalf("legacy certificate status = %d, want 404", missingResponse.Code)
	}
}

func TestCertificateDetailHandlesProviderFailure(t *testing.T) {
	provider := failingCertificateProvider{}
	server, err := NewServer(Config{CertificateProvider: provider})
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	server.engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/certificates/server-cert", nil))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", response.Code)
	}
}

type failingCertificateProvider struct{}

func (failingCertificateProvider) List() ([]certificates.Info, error) {
	return nil, errors.New("read failure")
}

func (failingCertificateProvider) Get(string) (certificates.Info, error) {
	return certificates.Info{}, errors.New("read failure")
}
