package service

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/andrewbytecoder/nmq/internal/config/dynamic"
	"github.com/andrewbytecoder/nmq/pkg/types"
	"github.com/spiffe/go-spiffe/v2/bundle/x509bundle"
	"github.com/spiffe/go-spiffe/v2/spiffeid"
	"github.com/spiffe/go-spiffe/v2/spiffetls/tlsconfig"
	"github.com/spiffe/go-spiffe/v2/svid/x509svid"
)

// SpiffeX509Source allows to retrieve a x509 SVID and bundle.
type SpiffeX509Source interface {
	x509svid.Source
	x509bundle.Source
}

// TransportManager 传输管理器
type TransportManager struct {
	rtLock        sync.RWMutex
	roundTrippers map[string]http.RoundTripper
	configs       map[string]*dynamic.ServersTransport
	tlsConfigs    map[string]*tls.Config

	spiffeXSource SpiffeX509Source // interface
}

// NewTransportManger 创建传输管理器
func NewTransportManger(spiffeXSource SpiffeX509Source) *TransportManager {
	return &TransportManager{
		roundTrippers: make(map[string]http.RoundTripper),
		configs:       make(map[string]*dynamic.ServersTransport),
		tlsConfigs:    make(map[string]*tls.Config),
		spiffeXSource: spiffeXSource,
	}
}

type connWithTimeouts struct {
	net.Conn

	readTimeout  time.Duration
	writeTimeout time.Duration
}

func (c connWithTimeouts) Read(b []byte) (n int, err error) {
	if c.readTimeout > 0 {
		// Reset deadline before each successive read
		_ = c.SetReadDeadline(time.Now().Add(c.readTimeout))
		defer c.SetReadDeadline(time.Time{})
	}

	n, err = c.Conn.Read(b)
	if err != nil {
		return n, err
	}
	return n, err
}

func (c connWithTimeouts) Write(b []byte) (n int, err error) {
	if c.writeTimeout > 0 {
		// Reset deadline before after each successive write
		_ = c.SetWriteDeadline(time.Now().Add(c.writeTimeout))
		defer c.SetWriteDeadline(time.Time{})
	}
	n, err = c.Conn.Write(b)
	if err != nil {
		return n, err
	}
	return n, err
}

func customDialContext(d *net.Dialer, cfg *dynamic.ForwardingTimeouts) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		conn, err := d.DialContext(ctx, network, addr)

		if cfg.ReadTimeout <= 0 && cfg.WriteTimeout <= 0 {
			return conn, err
		}

		custom := &connWithTimeouts{
			Conn:         conn,
			readTimeout:  time.Duration(cfg.ReadTimeout),
			writeTimeout: time.Duration(cfg.WriteTimeout),
		}

		return custom, err
	}
}

// createRoundTripper creates an http.RoundTripper configured with the Transport configuration settings
// For the settings that can't be configured in Traefik it uses the default http.Transport settings
// An exception to this is theMaxIdleConns setting as we only provide the option MaxIdleConnsPerHost in Traefik at this point in time
// Setting this value to the default of 100 lead to confusing behavior and backwards compatibility issues.
func (t *TransportManager) createRoundTripper(cfg *dynamic.ServersTransport, tlsConfig *tls.Config) (http.RoundTripper, error) {
	if cfg == nil {
		return nil, errors.New("no transport configuration given")
	}

	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	if cfg.ForwardingTimeouts != nil {
		dialer.Timeout = time.Duration(cfg.ForwardingTimeouts.DialTimeout)
	}

	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dialer.DialContext,
		MaxIdleConnsPerHost:   cfg.MaxIdleConnsPerHost,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		TLSClientConfig:       tlsConfig,
		ReadBufferSize:        64 * 1024,
		WriteBufferSize:       64 * 1024,
	}

	if cfg.ForwardingTimeouts != nil {
		transport.ResponseHeaderTimeout = time.Duration(cfg.ForwardingTimeouts.ResponseHeaderTimeout)
		transport.IdleConnTimeout = time.Duration(cfg.ForwardingTimeouts.IdleConnTimeout)
		transport.DialContext = customDialContext(dialer, cfg.ForwardingTimeouts)

		// The forwarding timeout names come from the x/net/http2.Transport fields (ReadIdleTimeout/PingTimeout)
		// which were used to configure the HTTP/2 health checks before the net/http native  support go 1.24
		// HTTP2Config.SetPingTimeout carries the same semantics as ReadIdleTimeout
		// the delay without any frame received on a connection after which a ping health check is seent
		// the field was renamed when the HTTP/2 confiuration moved to net/http, see https://go.dev/issue/67813
		// The HTTP2 config does not enable HTTP2 protocol, it is used to configure the health checks
		transport.HTTP2 = &http.HTTP2Config{
			SendPingTimeout: time.Duration(cfg.ForwardingTimeouts.ReadIdleTimeout),
			PingTimeout:     time.Duration(cfg.ForwardingTimeouts.PingTimeout),
		}
	}

	// Return directly HTTP/1.1 transport when HTTP/2 is disabled
	if cfg.DisableHTTP2 {
		return &kerberosRoundTripper{
			OriginalRoundTripper: transport,
			new: func() http.RoundTripper {
				return transport.Clone()
			},
		}, nil
	}
	rt := newSmartRoundTripper(transport)
	return &kerberosRoundTripper{
		OriginalRoundTripper: rt,
		new:                  func() http.RoundTripper { return rt.Clone() },
	}, nil
}

type stickyRoundTripper struct {
	RoundTripper http.RoundTripper
}

type transportKeyType string

var transportKey = transportKeyType("transport")

func AddTransportOnContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, transportKey, &stickyRoundTripper{})
}

type kerberosRoundTripper struct {
	new func() http.RoundTripper

	OriginalRoundTripper http.RoundTripper
}

func (k *kerberosRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	value, ok := request.Context().Value(transportKey).(*stickyRoundTripper)
	if !ok {
		return k.OriginalRoundTripper.RoundTrip(request)
	}

	if value.RoundTripper != nil {
		return value.RoundTripper.RoundTrip(request)
	}

	// If we found that we are authenticating with Kerberos (Negotiate) or NTLM.
	// We put a dedicated roundTripper in the ConContext
	// This will stick the next calls to the same connection with the backend
	resp, err := k.OriginalRoundTripper.RoundTrip(request)
	if err == nil && containsNTLMorNegotiate(resp.Header.Values("WWW-Authenticate")) {
		value.RoundTripper = k.new()
	}

	return resp, err
}

func containsNTLMorNegotiate(h []string) bool {
	// 结合正则或者其他func 可以实现对slice的任意字符串的查找
	return slices.ContainsFunc(h, func(s string) bool {
		return strings.HasPrefix(s, "NTLM") || strings.HasPrefix(s, "Negotiate")
	})
}

func createRootCACertPool(rootCAs []types.FileOrContent) *x509.CertPool {
	if len(rootCAs) == 0 {
		return nil
	}
	roots := x509.NewCertPool()

	for _, cert := range rootCAs {
		certContent, err := cert.Read()
		if err != nil {
			continue
		}
		roots.AppendCertsFromPEM(certContent)
	}

	return roots
}

func buildSpiffeAuthorizer(cfg *dynamic.Spiffe) (tlsconfig.Authorizer, error) {
	switch {
	case len(cfg.IDs) > 0:
		spiffeIDs := make([]spiffeid.ID, 0, len(cfg.IDs))
		for _, rawID := range cfg.IDs {
			id, err := spiffeid.FromString(rawID)
			if err != nil {
				return nil, fmt.Errorf("parsing SPIFFE ID: %w", err)
			}
			spiffeIDs = append(spiffeIDs, id)
		}
		return tlsconfig.AuthorizeOneOf(spiffeIDs...), nil
	case cfg.TrustDomain != "":
		td, err := spiffeid.TrustDomainFromString(cfg.TrustDomain)
		if err != nil {
			return nil, fmt.Errorf("parsing trust domain: %w", err)
		}
		return tlsconfig.AuthorizeMemberOf(td), nil
	default:
		return tlsconfig.AuthorizeAny(), nil
	}
}
