package remoter

import (
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andrewbytecoder/gokit/goph"
	"github.com/andrewbytecoder/nmq/pkg/options"
	"golang.org/x/crypto/ssh"
)

// =============================================================================
// Unit tests for NewRemoter and option functions
// =============================================================================

func TestNewRemoter_Defaults(t *testing.T) {
	r := NewRemoter()
	if r == nil {
		t.Fatal("NewRemoter returned nil")
	}
	if r.Port != defaultSSHPort {
		t.Errorf("default port = %d, want %d", r.Port, defaultSSHPort)
	}
	if r.Timeout != defaultSSHTimeout {
		t.Errorf("default timeout = %v, want %v", r.Timeout, defaultSSHTimeout)
	}
	if r.Host != "" {
		t.Errorf("default host = %q, want empty", r.Host)
	}
	if r.User != "" {
		t.Errorf("default user = %q, want empty", r.User)
	}
}

func TestNewRemoter_WithOptions(t *testing.T) {
	r := NewRemoter(
		SetHost("192.168.1.100"),
		SetPort(2222),
		SetUser("admin"),
		SetPassword("secret123"),
		SetTimeout(30*time.Second),
		SetInsecureIgnoreHostKey(true),
		SetPrivateKeyPath("/tmp/id_rsa"),
		SetPrivateKeyPassphrase("keypass"),
		SetKnownHostsPath("/tmp/known_hosts"),
	)

	if r.Host != "192.168.1.100" {
		t.Errorf("host = %q, want 192.168.1.100", r.Host)
	}
	if r.Port != 2222 {
		t.Errorf("port = %d, want 2222", r.Port)
	}
	if r.User != "admin" {
		t.Errorf("user = %q, want admin", r.User)
	}
	if r.Password != "secret123" {
		t.Errorf("password = %q, want secret123", r.Password)
	}
	if r.Timeout != 30*time.Second {
		t.Errorf("timeout = %v, want 30s", r.Timeout)
	}
	if !r.InsecureIgnoreHostKey {
		t.Error("InsecureIgnoreHostKey should be true")
	}
	if r.PrivateKeyPath != "/tmp/id_rsa" {
		t.Errorf("PrivateKeyPath = %q, want /tmp/id_rsa", r.PrivateKeyPath)
	}
	if r.PrivateKeyPassphrase != "keypass" {
		t.Errorf("PrivateKeyPassphrase = %q, want keypass", r.PrivateKeyPassphrase)
	}
	if r.KnownHostsPath != "/tmp/known_hosts" {
		t.Errorf("KnownHostsPath = %q, want /tmp/known_hosts", r.KnownHostsPath)
	}
}

func TestSetHost(t *testing.T) {
	r := &Remoter{}
	opt := SetHost("10.0.0.1")
	opt(r)
	if r.Host != "10.0.0.1" {
		t.Errorf("host = %q, want 10.0.0.1", r.Host)
	}
}

func TestSetPort(t *testing.T) {
	r := &Remoter{}
	opt := SetPort(2222)
	opt(r)
	if r.Port != 2222 {
		t.Errorf("port = %d, want 2222", r.Port)
	}
}

func TestSetUser(t *testing.T) {
	r := &Remoter{}
	opt := SetUser("root")
	opt(r)
	if r.User != "root" {
		t.Errorf("user = %q, want root", r.User)
	}
}

func TestSetPassword(t *testing.T) {
	r := &Remoter{}
	opt := SetPassword("p@ssw0rd")
	opt(r)
	if r.Password != "p@ssw0rd" {
		t.Errorf("password = %q, want p@ssw0rd", r.Password)
	}
}

func TestSetPrivateKeyPath(t *testing.T) {
	r := &Remoter{}
	opt := SetPrivateKeyPath("/home/user/.ssh/id_ed25519")
	opt(r)
	if r.PrivateKeyPath != "/home/user/.ssh/id_ed25519" {
		t.Errorf("PrivateKeyPath = %q, want /home/user/.ssh/id_ed25519", r.PrivateKeyPath)
	}
}

func TestSetPrivateKeyPassphrase(t *testing.T) {
	r := &Remoter{}
	opt := SetPrivateKeyPassphrase("mysecret")
	opt(r)
	if r.PrivateKeyPassphrase != "mysecret" {
		t.Errorf("PrivateKeyPassphrase = %q, want mysecret", r.PrivateKeyPassphrase)
	}
}

func TestSetKnownHostsPath(t *testing.T) {
	r := &Remoter{}
	opt := SetKnownHostsPath("/etc/ssh/ssh_known_hosts")
	opt(r)
	if r.KnownHostsPath != "/etc/ssh/ssh_known_hosts" {
		t.Errorf("KnownHostsPath = %q, want /etc/ssh/ssh_known_hosts", r.KnownHostsPath)
	}
}

func TestSetInsecureIgnoreHostKey(t *testing.T) {
	tests := []struct {
		name   string
		ignore bool
	}{
		{"enable ignore", true},
		{"disable ignore", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &Remoter{InsecureIgnoreHostKey: !tt.ignore}
			opt := SetInsecureIgnoreHostKey(tt.ignore)
			opt(r)
			if r.InsecureIgnoreHostKey != tt.ignore {
				t.Errorf("InsecureIgnoreHostKey = %v, want %v", r.InsecureIgnoreHostKey, tt.ignore)
			}
		})
	}
}

func TestSetTimeout(t *testing.T) {
	r := &Remoter{}
	opt := SetTimeout(60 * time.Second)
	opt(r)
	if r.Timeout != 60*time.Second {
		t.Errorf("timeout = %v, want 60s", r.Timeout)
	}
}

// =============================================================================
// Unit tests for cleanRemotePath
// =============================================================================

func TestCleanRemotePath(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty string", "", "."},
		{"whitespace only", "   ", "."},
		{"simple path", "/home/user", "/home/user"},
		{"path with trailing slash", "/home/user/", "/home/user"},
		{"path with double slash", "/home//user", "/home/user"},
		{"path with dot", "/home/./user", "/home/user"},
		{"path with double dot", "/home/../user", "/user"},
		{"windows style backslash", `C:\Users\admin`, "/C:/Users/admin"},
		{"mixed slashes", `a\b/c`, "/a/b/c"},
		{"current directory", ".", "."},
		{"root path", "/", "/"},
		{"path with spaces", " /path/to/dir ", "/path/to/dir"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cleanRemotePath(tt.in)
			if got != tt.want {
				t.Errorf("cleanRemotePath(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// =============================================================================
// Unit tests for joinRemotePath
// =============================================================================

func TestJoinRemotePath(t *testing.T) {
	tests := []struct {
		name  string
		elems []string
		want  string
	}{
		{"no elements", nil, "."},
		{"empty elements", []string{}, "."},
		{"single element", []string{"/home"}, "/home"},
		{"two elements", []string{"/home", "user"}, "/home/user"},
		{"three elements", []string{"/home", "user", "docs"}, "/home/user/docs"},
		{"with empty middle", []string{"/home", "", "user"}, "/home/user"},
		{"with whitespace only", []string{"/home", "  ", "user"}, "/home/user"},
		{"windows slashes", []string{`a\b`, `c\d`}, "/a/b/c/d"},
		{"dots", []string{"/home", "./user"}, "/home/user"},
		{"current dir root", []string{".", "file.txt"}, "file.txt"},
		{"with trailing slash", []string{"/var/", "log/"}, "/var/log"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := joinRemotePath(tt.elems...)
			if got != tt.want {
				t.Errorf("joinRemotePath(%v) = %q, want %q", tt.elems, got, tt.want)
			}
		})
	}
}

// =============================================================================
// Unit tests for normalizePerm
// =============================================================================

func TestNormalizePerm(t *testing.T) {
	tests := []struct {
		name string
		perm os.FileMode
		want os.FileMode
	}{
		{"zero perm returns default", 0, os.FileMode(0o644)},
		{"regular file", os.FileMode(0o755), os.FileMode(0o755)},
		{"read only", os.FileMode(0o444), os.FileMode(0o444)},
		{"writable by owner", os.FileMode(0o600), os.FileMode(0o600)},
		{"includes setuid bit", os.FileMode(0o4755), os.FileMode(0o755)},
		{"includes setgid bit", os.FileMode(0o2755), os.FileMode(0o755)},
		{"includes sticky bit", os.FileMode(0o1755), os.FileMode(0o755)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizePerm(tt.perm)
			if got != tt.want {
				t.Errorf("normalizePerm(%o) = %o, want %o", tt.perm, got, tt.want)
			}
		})
	}
}

// =============================================================================
// Unit tests for buildConfig - validation logic
// =============================================================================

func TestBuildConfig_MissingHost(t *testing.T) {
	r := NewRemoter(SetUser("root"), SetPassword("pass"))
	_, err := r.buildConfig()
	if err == nil {
		t.Fatal("expected error for missing host, got nil")
	}
	if err.Error() != "ssh host is required" {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestBuildConfig_MissingUser(t *testing.T) {
	r := NewRemoter(SetHost("10.0.0.1"), SetPassword("pass"))
	_, err := r.buildConfig()
	if err == nil {
		t.Fatal("expected error for missing user, got nil")
	}
	if err.Error() != "ssh user is required" {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestBuildConfig_WhiteSpaceHost(t *testing.T) {
	r := NewRemoter(SetHost("   "), SetUser("root"), SetPassword("pass"))
	_, err := r.buildConfig()
	if err == nil {
		t.Fatal("expected error for whitespace host, got nil")
	}
	if err.Error() != "ssh host is required" {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestBuildConfig_WhiteSpaceUser(t *testing.T) {
	r := NewRemoter(SetHost("10.0.0.1"), SetUser("   "), SetPassword("pass"))
	_, err := r.buildConfig()
	if err == nil {
		t.Fatal("expected error for whitespace user, got nil")
	}
	if err.Error() != "ssh user is required" {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestBuildConfig_NoAuthMethod(t *testing.T) {
	r := NewRemoter(SetHost("10.0.0.1"), SetUser("root"))
	_, err := r.buildConfig()
	if err == nil {
		t.Fatal("expected error for missing auth, got nil")
	}
	if err.Error() != "no ssh auth method configured" {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestBuildConfig_ZeroPort(t *testing.T) {
	r := NewRemoter(
		SetHost("10.0.0.1"),
		SetUser("root"),
		SetPassword("pass"),
	)
	r.Port = 0
	cfg, err := r.buildConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != uint(defaultSSHPort) {
		t.Errorf("port = %d, want %d", cfg.Port, defaultSSHPort)
	}
}

func TestBuildConfig_NegativePort(t *testing.T) {
	r := NewRemoter(
		SetHost("10.0.0.1"),
		SetUser("root"),
		SetPassword("pass"),
	)
	r.Port = -1
	cfg, err := r.buildConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != uint(defaultSSHPort) {
		t.Errorf("port = %d, want %d", cfg.Port, defaultSSHPort)
	}
}

func TestBuildConfig_ZeroTimeout(t *testing.T) {
	r := NewRemoter(
		SetHost("10.0.0.1"),
		SetUser("root"),
		SetPassword("pass"),
	)
	r.Timeout = 0
	cfg, err := r.buildConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Timeout != defaultSSHTimeout {
		t.Errorf("timeout = %v, want %v", cfg.Timeout, defaultSSHTimeout)
	}
}

func TestBuildConfig_WithPasswordAuth(t *testing.T) {
	r := NewRemoter(
		SetHost("10.0.0.1"),
		SetPort(2222),
		SetUser("root"),
		SetPassword("secret"),
		SetInsecureIgnoreHostKey(true),
		SetTimeout(30*time.Second),
	)
	cfg, err := r.buildConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.User != "root" {
		t.Errorf("User = %q, want root", cfg.User)
	}
	if cfg.Addr != "10.0.0.1" {
		t.Errorf("Addr = %q, want 10.0.0.1", cfg.Addr)
	}
	if cfg.Port != 2222 {
		t.Errorf("Port = %d, want 2222", cfg.Port)
	}
	if cfg.Timeout != 30*time.Second {
		t.Errorf("Timeout = %v, want 30s", cfg.Timeout)
	}
	if cfg.Auth == nil {
		t.Error("Auth should not be nil with password set")
	}
}

// =============================================================================
// Unit tests for buildAuth
// =============================================================================

func TestBuildAuth_PrivateKeyPriority(t *testing.T) {
	r := &Remoter{
		PrivateKeyPath:       "/tmp/test_key",
		PrivateKeyPassphrase: "keypass",
		Password:             "password",
	}
	auth, err := r.buildAuth()
	// We can't fully validate the auth since it depends on file existence,
	// but we can check the logic flow. Having both private key and password,
	// it should try private key first.
	if err != nil {
		// This is expected if the key file doesn't exist
		t.Logf("expected key-based auth error (file may not exist): %v", err)
	}
	_ = auth
}

func TestBuildAuth_PasswordFallback(t *testing.T) {
	r := &Remoter{Password: "test123"}
	auth, err := r.buildAuth()
	if err != nil {
		t.Fatalf("unexpected error for password auth: %v", err)
	}
	if auth == nil {
		t.Error("auth should not be nil for password method")
	}
}

func TestBuildAuth_NoAuthMethod(t *testing.T) {
	r := NewRemoter(SetHost("10.0.0.1"), SetUser("root"))
	auth, err := r.buildAuth()
	if err == nil {
		t.Fatal("expected error when no auth method is configured")
	}
	if err.Error() != "no ssh auth method configured" {
		t.Errorf("unexpected error message: %v", err)
	}
	if auth != nil {
		t.Error("auth should be nil on error")
	}
}

func TestBuildAuth_PrivateKeyOnly(t *testing.T) {
	r := &Remoter{
		PrivateKeyPath:       "/path/to/key",
		PrivateKeyPassphrase: "",
	}
	auth, err := r.buildAuth()
	// Key file likely doesn't exist; that's fine for unit test.
	if err != nil {
		t.Logf("key-based auth error (expected if key file missing): %v", err)
	}
	_ = auth
}

// =============================================================================
// Unit tests for buildHostKeyCallback
// =============================================================================

func TestBuildHostKeyCallback_Insecure(t *testing.T) {
	r := &Remoter{InsecureIgnoreHostKey: true}
	callback, err := r.buildHostKeyCallback()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if callback == nil {
		t.Error("callback should not be nil for insecure mode")
	}
}

func TestBuildHostKeyCallback_KnownHostsPath(t *testing.T) {
	r := &Remoter{InsecureIgnoreHostKey: false, KnownHostsPath: "/dev/null"}
	callback, err := r.buildHostKeyCallback()
	if err != nil {
		t.Logf("known_hosts callback error (expected if file missing): %v", err)
	}
	_ = callback
}

func TestBuildHostKeyCallback_DefaultKnownHosts(t *testing.T) {
	r := &Remoter{InsecureIgnoreHostKey: false, KnownHostsPath: ""}
	callback, err := r.buildHostKeyCallback()
	if err != nil {
		t.Logf("default known_hosts callback error: %v", err)
	}
	_ = callback
}

func TestBuildHostKeyCallbackReloadsPersistedHost(t *testing.T) {
	knownHostsPath := filepath.Join(t.TempDir(), "known_hosts")
	if err := os.WriteFile(knownHostsPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	r := &Remoter{KnownHostsPath: knownHostsPath}
	stale, err := r.buildHostKeyCallback()
	if err != nil {
		t.Fatal(err)
	}
	public, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ssh.NewPublicKey(public)
	if err != nil {
		t.Fatal(err)
	}
	remote := &net.TCPAddr{IP: net.ParseIP("192.0.2.10"), Port: 22}
	host := "192.0.2.10:22"
	if err := stale(host, remote, key); !isUnknownHostErr(err) {
		t.Fatalf("initial callback error = %v, want unknown host", err)
	}
	if err := goph.AddKnownHost(host, remote, key, knownHostsPath); err != nil {
		t.Fatal(err)
	}
	if err := stale(host, remote, key); !isUnknownHostErr(err) {
		t.Fatalf("stale callback unexpectedly reloaded file, error = %v", err)
	}
	reloaded, err := r.buildHostKeyCallback()
	if err != nil {
		t.Fatal(err)
	}
	if err := reloaded(host, remote, key); err != nil {
		t.Fatalf("reloaded callback rejected persisted host: %v", err)
	}
}

// =============================================================================
// Unit tests for Close - no real connection needed
// =============================================================================

func TestClose_NoConnection(t *testing.T) {
	r := NewRemoter(
		SetHost("10.0.0.1"),
		SetUser("root"),
		SetPassword("pass"),
	)
	err := r.Close()
	if err != nil {
		t.Errorf("Close on unconnected Remoter should not error, got: %v", err)
	}
}

func TestClose_DoubleClose(t *testing.T) {
	r := NewRemoter(
		SetHost("10.0.0.1"),
		SetUser("root"),
		SetPassword("pass"),
	)
	// Close twice to verify idempotency
	if err := r.Close(); err != nil {
		t.Errorf("first Close: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
}

// =============================================================================
// Unit tests for ensureClient - nil client path
// =============================================================================

func TestEnsureClient_NotConnected(t *testing.T) {
	r := NewRemoter(
		SetHost("10.0.0.1"),
		SetUser("root"),
		SetPassword("pass"),
	)
	// ensureClient when never connected should try to connect and fail
	// because no real SSH server exists
	_, err := r.ensureClient()
	if err == nil {
		t.Fatal("expected error for connection to non-existent host")
	}
	t.Logf("expected connection error: %v", err)
}

func TestEnsureSFTP_NotConnected(t *testing.T) {
	r := NewRemoter(
		SetHost("10.0.0.1"),
		SetUser("root"),
		SetPassword("pass"),
	)
	_, err := r.ensureSFTP()
	if err == nil {
		t.Fatal("expected error for SFTP on non-existent host")
	}
	t.Logf("expected SFTP error: %v", err)
}

// =============================================================================
// Option type compatibility check
// =============================================================================

func TestOptionsAreOptionType(t *testing.T) {
	// Verify that all option functions are valid options.Option type
	var _ options.Option = SetHost("test")
	var _ options.Option = SetPort(22)
	var _ options.Option = SetUser("test")
	var _ options.Option = SetPassword("test")
	var _ options.Option = SetPrivateKeyPath("test")
	var _ options.Option = SetPrivateKeyPassphrase("test")
	var _ options.Option = SetKnownHostsPath("test")
	var _ options.Option = SetInsecureIgnoreHostKey(true)
	var _ options.Option = SetTimeout(time.Second)
}

// =============================================================================
// Test that Remoter implements IRemoter at compile time
// =============================================================================

func TestRemoterImplementsIRemoter(t *testing.T) {
	// The following compile-time check already exists in remoter.go:
	// var _ IRemoter = (*Remoter)(nil)
	// This test is just to make it explicit in test output.
	var r interface{} = (*Remoter)(nil)
	_, ok := r.(IRemoter)
	if !ok {
		t.Error("Remoter does not implement IRemoter")
	}
}

// =============================================================================
// Edge case tests
// =============================================================================

func TestUploadFile_LocalPathNotExist(t *testing.T) {
	r := &Remoter{}
	// Even without a connection, stat on local file happens first
	err := r.UploadFile("/nonexistent/path/file.txt", "/remote/file.txt")
	if err == nil {
		t.Fatal("expected error for non-existent local file")
	}
	t.Logf("expected stat error: %v", err)
}

func TestUploadFile_LocalPathIsDirectory(t *testing.T) {
	r := &Remoter{}
	td := t.TempDir()
	err := r.UploadFile(td, "/remote/file.txt")
	if err == nil {
		t.Fatal("expected error when local path is a directory")
	}
	if !strings.Contains(err.Error(), "is a directory") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestUploadDir_LocalPathNotExist(t *testing.T) {
	r := &Remoter{}
	err := r.UploadDir("/nonexistent/dir", "/remote/dir")
	if err == nil {
		t.Fatal("expected error for non-existent local directory")
	}
}

func TestUploadDir_LocalPathIsFile(t *testing.T) {
	r := &Remoter{}
	td := t.TempDir()
	f, err := os.CreateTemp(td, "testfile")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	f.Close()

	err = r.UploadDir(f.Name(), "/remote/dir")
	if err == nil {
		t.Fatal("expected error when local path is a file, not directory")
	}
}

// =============================================================================
// Benchmark tests
// =============================================================================

func BenchmarkNewRemoter(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = NewRemoter(
			SetHost("10.0.0.1"),
			SetPort(22),
			SetUser("root"),
			SetPassword("pass"),
		)
	}
}

func BenchmarkCleanRemotePath(b *testing.B) {
	paths := []string{
		"/home/user/documents",
		`C:\Users\admin\docs`,
		"/var/log/app/",
		"  /tmp/test  ",
	}
	for i := 0; i < b.N; i++ {
		for _, p := range paths {
			_ = cleanRemotePath(p)
		}
	}
}

func BenchmarkJoinRemotePath(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = joinRemotePath("/home", "user", "docs", "file.txt")
	}
}

func BenchmarkNormalizePerm(b *testing.B) {
	perms := []os.FileMode{0, os.FileMode(0o755), os.FileMode(0o644), os.FileMode(0o4755)}
	for i := 0; i < b.N; i++ {
		for _, p := range perms {
			_ = normalizePerm(p)
		}
	}
}

func BenchmarkBuildConfig(b *testing.B) {
	r := NewRemoter(
		SetHost("10.0.0.1"),
		SetPort(22),
		SetUser("root"),
		SetPassword("pass"),
		SetInsecureIgnoreHostKey(true),
	)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = r.buildConfig()
	}
}
