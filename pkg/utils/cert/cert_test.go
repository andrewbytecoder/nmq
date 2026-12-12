package cert

import (
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestEnsureCertFilesCreatesTenYearCertificate(t *testing.T) {
	root := t.TempDir()
	certFile := filepath.Join(root, "server.crt")
	keyFile := filepath.Join(root, "server.key")

	if err := EnsureCertFiles(certFile, keyFile); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(certFile)
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(content)
	if block == nil {
		t.Fatal("certificate PEM block was not written")
	}
	certificate, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	validity := certificate.NotAfter.Sub(certificate.NotBefore)
	if validity < 9*365*24*time.Hour || validity > 11*365*24*time.Hour {
		t.Fatalf("certificate validity = %s, want approximately 10 years", validity)
	}
}

func TestResolveFilePaths(t *testing.T) {
	certFile, keyFile := ResolveFilePaths("/home/ncp", "")
	if certFile != filepath.Join("/home/ncp", "certs", "server.crt") || keyFile != filepath.Join("/home/ncp", "certs", "server.key") {
		t.Fatalf("default paths = %q, %q", certFile, keyFile)
	}
	certFile, keyFile = ResolveFilePaths("/unused", "/etc/ncp/tls")
	if certFile != filepath.Join("/etc/ncp/tls", "server.crt") || keyFile != filepath.Join("/etc/ncp/tls", "server.key") {
		t.Fatalf("configured paths = %q, %q", certFile, keyFile)
	}
}
