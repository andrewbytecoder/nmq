package kube

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.uber.org/zap"
	"k8s.io/apimachinery/pkg/version"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

func TestDeferredKubeClientLoadsOnFirstUse(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("KUBECONFIG", "")
	client := NewDeferredKubeClient(
		SetCtxt(context.Background()),
		SetLogger(zap.NewNop()),
		SetTimeout(1),
		SetKubeConfig(filepath.Join(t.TempDir(), "missing-kubeconfig")),
	)
	if client == nil {
		t.Fatal("expected deferred client")
	}
	if _, err := client.GetNodeInfo(); err == nil {
		t.Fatal("expected first use to report the missing kubeconfig")
	} else if !IsConfigurationUnavailable(err) {
		t.Fatalf("missing kubeconfig error was not classified as unavailable: %v", err)
	}
}

func TestIsConfigurationUnavailableDoesNotHideClusterFailures(t *testing.T) {
	for _, err := range []error{
		errors.New("x509: certificate signed by unknown authority"),
		&os.PathError{Op: "open", Path: "/etc/kubernetes/pki/ca.crt", Err: os.ErrNotExist},
		errors.New("dial tcp 10.0.0.1:6443: connect: connection refused"),
		context.DeadlineExceeded,
	} {
		if IsConfigurationUnavailable(err) {
			t.Fatalf("cluster failure was classified as unconfigured: %v", err)
		}
	}
}

func TestReloadAndWaitUsesRotatedKubeconfigCA(t *testing.T) {
	apiServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/version" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(version.Info{
			Major:      "1",
			Minor:      "26",
			GitVersion: "v1.26.12",
		}); err != nil {
			t.Errorf("write version response: %v", err)
		}
	}))
	defer apiServer.Close()

	oldCA := newTestCA(t)
	newCA := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: apiServer.Certificate().Raw,
	})

	kubeconfig := filepath.Join(t.TempDir(), "config")
	writeTestKubeconfig(t, kubeconfig, apiServer.URL, oldCA)
	client := NewDeferredKubeClient(SetKubeConfig(kubeconfig))
	if err := client.Reload(); err != nil {
		t.Fatalf("load stale kubeconfig: %v", err)
	}
	if _, err := client.ks.Discovery().ServerVersion(); err == nil {
		t.Fatal("expected stale CA to fail TLS verification")
	}

	writeTestKubeconfig(t, kubeconfig, apiServer.URL, newCA)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.ReloadAndWait(ctx, time.Second, time.Millisecond); err != nil {
		t.Fatalf("reload client after CA rotation: %v", err)
	}
	if _, err := client.ks.Discovery().ServerVersion(); err != nil {
		t.Fatalf("verify reloaded client: %v", err)
	}
}

func newTestCA(t *testing.T) []byte {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate test CA key: %v", err)
	}
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	certificate, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("generate test CA certificate: %v", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificate})
}

func writeTestKubeconfig(t *testing.T, path, server string, caData []byte) {
	t.Helper()
	config := clientcmdapi.Config{
		Clusters: map[string]*clientcmdapi.Cluster{
			"test": {
				Server:                   server,
				CertificateAuthorityData: caData,
			},
		},
		AuthInfos: map[string]*clientcmdapi.AuthInfo{
			"test": {},
		},
		Contexts: map[string]*clientcmdapi.Context{
			"test": {
				Cluster:  "test",
				AuthInfo: "test",
			},
		},
		CurrentContext: "test",
	}
	data, err := clientcmd.Write(config)
	if err != nil {
		t.Fatalf("serialize kubeconfig: %v", err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatalf("write kubeconfig: %v", err)
	}
}
