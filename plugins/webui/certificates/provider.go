package certificates

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"time"
)

var ErrNotFound = errors.New("certificate not found")

type Info struct {
	Name                 string   `json:"name"`
	CommonName           string   `json:"commonName"`
	Organization         string   `json:"organization"`
	Country              string   `json:"country"`
	Status               string   `json:"status"`
	Resolver             string   `json:"resolver"`
	NotBefore            string   `json:"notBefore"`
	NotAfter             string   `json:"notAfter"`
	SANs                 []string `json:"sans"`
	IssuerCN             string   `json:"issuerCN"`
	IssuerOrg            string   `json:"issuerOrg"`
	IssuerCountry        string   `json:"issuerCountry"`
	Version              string   `json:"version"`
	SerialNumber         string   `json:"serialNumber"`
	KeyType              string   `json:"keyType"`
	KeySize              int      `json:"keySize"`
	SignatureAlgorithm   string   `json:"signatureAlgorithm"`
	CertFingerprint      string   `json:"certFingerprint"`
	PublicKeyFingerprint string   `json:"publicKeyFingerprint"`
}

type Provider interface {
	List() ([]Info, error)
	Get(name string) (Info, error)
}

type FileProvider struct {
	certFile string
	now      func() time.Time
}

func NewFileProvider(certFile string) *FileProvider {
	return &FileProvider{certFile: certFile, now: time.Now}
}

func (p *FileProvider) List() ([]Info, error) {
	content, err := os.ReadFile(p.certFile)
	if errors.Is(err, os.ErrNotExist) {
		return []Info{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read HTTPS certificate: %w", err)
	}

	block, _ := pem.Decode(content)
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, errors.New("HTTPS certificate is not a PEM certificate")
	}
	certificate, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse HTTPS certificate: %w", err)
	}

	return []Info{certificateInfo(certificate, p.now())}, nil
}

func (p *FileProvider) Get(name string) (Info, error) {
	items, err := p.List()
	if err != nil {
		return Info{}, err
	}
	for _, item := range items {
		if item.Name == name {
			return item, nil
		}
	}
	return Info{}, ErrNotFound
}

func certificateInfo(certificate *x509.Certificate, now time.Time) Info {
	publicKeyDER, _ := x509.MarshalPKIXPublicKey(certificate.PublicKey)
	resolver := "external"
	if reflect.DeepEqual(certificate.RawSubject, certificate.RawIssuer) {
		resolver = "self-signed"
	}
	sans := append([]string(nil), certificate.DNSNames...)
	for _, address := range certificate.IPAddresses {
		sans = append(sans, address.String())
	}
	return Info{
		Name: "server-cert", CommonName: certificate.Subject.CommonName,
		Organization: first(certificate.Subject.Organization), Country: first(certificate.Subject.Country),
		Status: certificateStatus(certificate, now), Resolver: resolver,
		NotBefore: certificate.NotBefore.UTC().Format(time.RFC3339), NotAfter: certificate.NotAfter.UTC().Format(time.RFC3339),
		SANs: sans, IssuerCN: certificate.Issuer.CommonName,
		IssuerOrg: first(certificate.Issuer.Organization), IssuerCountry: first(certificate.Issuer.Country),
		Version: fmt.Sprint(certificate.Version), SerialNumber: strings.ToUpper(certificate.SerialNumber.Text(16)),
		KeyType: keyType(certificate.PublicKey), KeySize: keySize(certificate.PublicKey),
		SignatureAlgorithm: certificate.SignatureAlgorithm.String(), CertFingerprint: fingerprint(certificate.Raw),
		PublicKeyFingerprint: fingerprint(publicKeyDER),
	}
}

func certificateStatus(certificate *x509.Certificate, now time.Time) string {
	if now.Before(certificate.NotBefore) || !now.Before(certificate.NotAfter) {
		return "expired"
	}
	if certificate.NotAfter.Sub(now) <= 30*24*time.Hour {
		return "warning"
	}
	return "enabled"
}

func keyType(publicKey any) string {
	switch publicKey.(type) {
	case *rsa.PublicKey:
		return "RSA"
	case *ecdsa.PublicKey:
		return "ECDSA"
	case ed25519.PublicKey:
		return "Ed25519"
	default:
		return fmt.Sprintf("%T", publicKey)
	}
}

func keySize(publicKey any) int {
	switch key := publicKey.(type) {
	case *rsa.PublicKey:
		return key.N.BitLen()
	case *ecdsa.PublicKey:
		return key.Curve.Params().BitSize
	case ed25519.PublicKey:
		return len(key) * 8
	default:
		return 0
	}
}

func fingerprint(content []byte) string {
	digest := sha256.Sum256(content)
	encoded := strings.ToUpper(hex.EncodeToString(digest[:]))
	parts := make([]string, 0, len(encoded)/2)
	for index := 0; index < len(encoded); index += 2 {
		parts = append(parts, encoded[index:index+2])
	}
	return strings.Join(parts, ":")
}

func first(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}
