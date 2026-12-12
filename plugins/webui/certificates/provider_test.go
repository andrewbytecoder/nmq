package certificates

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/andrewbytecoder/nmq/pkg/utils/cert"
)

func TestFileProviderReadsActualNCPServerCertificate(t *testing.T) {
	root := t.TempDir()
	certFile := filepath.Join(root, "server.crt")
	keyFile := filepath.Join(root, "server.key")
	if err := cert.EnsureCertFiles(certFile, keyFile); err != nil {
		t.Fatal(err)
	}

	provider := NewFileProvider(certFile)
	provider.now = func() time.Time { return time.Now() }
	items, err := provider.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("certificate count = %d, want 1", len(items))
	}
	item := items[0]
	if item.Name != "server-cert" || item.CommonName != "ncp-dpproxy" || item.Status != "enabled" {
		t.Fatalf("unexpected certificate: %+v", item)
	}
	if item.Resolver != "self-signed" || item.KeyType != "ECDSA" || item.KeySize != 256 {
		t.Fatalf("unexpected certificate metadata: %+v", item)
	}
	if len(item.SANs) != 2 || item.SANs[0] != "localhost" || item.SANs[1] != "ncp-dpproxy" {
		t.Fatalf("SANs = %v", item.SANs)
	}
	if item.CertFingerprint == "" || item.PublicKeyFingerprint == "" {
		t.Fatal("certificate fingerprints were not populated")
	}

	loaded, err := provider.Get("server-cert")
	if err != nil || loaded.CommonName != item.CommonName {
		t.Fatalf("Get() = %+v, %v", loaded, err)
	}
	if _, err := provider.Get("legacy-admin-cert"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("legacy certificate error = %v, want not found", err)
	}
}

func TestFileProviderReturnsEmptyInventoryWhenCertificateDoesNotExist(t *testing.T) {
	items, err := NewFileProvider(filepath.Join(t.TempDir(), "missing.crt")).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("certificate count = %d, want 0", len(items))
	}
}
