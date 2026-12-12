package install

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type guiFakeTarget struct {
	events []string
}

type recordingRemoter struct {
	events []string
}

func (r *recordingRemoter) GetNodeType() string { return "" }
func (r *recordingRemoter) GetHost() string     { return "10.0.0.2" }
func (r *recordingRemoter) Connect() error      { return nil }
func (r *recordingRemoter) Close() error        { return nil }
func (r *recordingRemoter) RunCmd(command string) ([]byte, error) {
	return r.RunCmdContext(context.Background(), command)
}
func (r *recordingRemoter) RunCmds(commands ...string) ([]byte, error) {
	return r.RunCmd(strings.Join(commands, " && "))
}
func (r *recordingRemoter) RunCmdContext(_ context.Context, command string) ([]byte, error) {
	r.events = append(r.events, "run "+command)
	return nil, nil
}
func (r *recordingRemoter) RunCmdsContext(ctx context.Context, commands ...string) ([]byte, error) {
	return r.RunCmdContext(ctx, strings.Join(commands, " && "))
}
func (r *recordingRemoter) UploadFile(localPath, remotePath string) error {
	r.events = append(r.events, "upload-file "+localPath+" -> "+remotePath)
	return nil
}
func (r *recordingRemoter) UploadDir(localDir, remoteDir string) error {
	r.events = append(r.events, "upload-dir "+localDir+" -> "+remoteDir)
	return nil
}
func (r *recordingRemoter) DownloadFile(_, _ string) error              { return nil }
func (r *recordingRemoter) PathExists(string) (bool, error)             { return false, nil }
func (r *recordingRemoter) CrateRemoteDir(string) error                 { return nil }
func (r *recordingRemoter) DeleteFile(string) error                     { return nil }
func (r *recordingRemoter) DeleteDir(string) error                      { return nil }
func (r *recordingRemoter) WriteFile(string, []byte, os.FileMode) error { return nil }
func (r *recordingRemoter) ReadFile(string) ([]byte, error)             { return nil, nil }

func (t *guiFakeTarget) InstallFile(_ context.Context, source, destination string, mode os.FileMode) error {
	t.events = append(t.events, fmt.Sprintf("file %s -> %s %04o", source, destination, mode.Perm()))
	return nil
}

func (t *guiFakeTarget) InstallDir(_ context.Context, source, destination string) error {
	t.events = append(t.events, fmt.Sprintf("dir %s -> %s", source, destination))
	return nil
}

func (t *guiFakeTarget) InstallContent(_ context.Context, _ []byte, destination string, mode os.FileMode) error {
	t.events = append(t.events, fmt.Sprintf("content -> %s %04o", destination, mode.Perm()))
	return nil
}

func (t *guiFakeTarget) Run(_ context.Context, name string, args ...string) error {
	t.events = append(t.events, strings.Join(append([]string{name}, args...), " "))
	return nil
}

func (t *guiFakeTarget) Output(ctx context.Context, name string, args ...string) ([]byte, error) {
	return nil, t.Run(ctx, name, args...)
}

func (t *guiFakeTarget) Close() error { return nil }

func TestInstallGUIHostReplacesFilesBeforeStartingNginx(t *testing.T) {
	target := &guiFakeTarget{}
	installer := &Installer{
		out: &bytes.Buffer{},
		remoteFactory: func(_ sshInstallOptions, _ io.Writer) (installTarget, error) {
			return target, nil
		},
	}
	opts := guiInstallOptions{nginxDir: defaultGUINginxDir, unitFile: defaultGUIUnitFile}
	if err := installer.installGUIHost(context.Background(), opts, []byte("unit"), sshInstallOptions{host: "10.0.0.2"}); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"/bin/sh -c if systemctl cat nginx.service >/dev/null 2>&1; then systemctl stop nginx.service; fi",
		"install -d /home/gui",
		"dir /home/gui/nginx -> /home/gui/nginx",
		"rm -f -- /usr/lib/systemd/system/nginx.service",
		"content -> /usr/lib/systemd/system/nginx.service 0644",
		"systemctl daemon-reload",
		"systemctl start nginx.service",
	}
	if !equalStrings(target.events, want) {
		t.Fatalf("events:\n%s\nwant:\n%s", strings.Join(target.events, "\n"), strings.Join(want, "\n"))
	}
}

func TestRemoteInstallDirStagesBeforeDeletingDestination(t *testing.T) {
	remote := &recordingRemoter{}
	target := &remoteInstallTarget{remote: remote, out: io.Discard, stage: "/tmp/nmqctl-install-test"}
	if err := target.InstallDir(context.Background(), "/home/gui/nginx", "/home/gui/nginx"); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"upload-dir /home/gui/nginx -> /tmp/nmqctl-install-test/1-nginx",
		"run 'rm' '-rf' '--' '/home/gui/nginx'",
		"run 'mv' '--' '/tmp/nmqctl-install-test/1-nginx' '/home/gui/nginx'",
	}
	if !equalStrings(remote.events, want) {
		t.Fatalf("events:\n%s\nwant:\n%s", strings.Join(remote.events, "\n"), strings.Join(want, "\n"))
	}
}

func TestValidateGUIInstallOptionsSupportsSharedOrPerHostCredentials(t *testing.T) {
	base := guiInstallOptions{
		nginxDir: defaultGUINginxDir, unitFile: defaultGUIUnitFile,
		sshHosts: []string{"10.0.0.1", "10.0.0.2"}, sshPort: defaultSSHPort,
	}
	shared := base
	shared.sshUsers = []string{"root"}
	shared.sshPasswords = []string{"secret"}
	if err := validateGUIInstallOptions(shared); err != nil {
		t.Fatalf("shared credentials: %v", err)
	}
	perHost := base
	perHost.sshUsers = []string{"root", "admin"}
	perHost.sshPasswords = []string{"first", "second"}
	if err := validateGUIInstallOptions(perHost); err != nil {
		t.Fatalf("per-host credentials: %v", err)
	}
	missing := base
	if err := validateGUIInstallOptions(missing); err == nil {
		t.Fatal("expected missing credentials to fail")
	}
	unsafe := shared
	unsafe.nginxDir = "/home"
	if err := validateGUIInstallOptions(unsafe); err == nil {
		t.Fatal("expected unsafe nginx directory to fail")
	}
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
