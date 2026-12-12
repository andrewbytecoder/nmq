package install

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andrewbytecoder/nmq/plugins/nmqctl/internal/common"
)

type fakeRunner struct {
	paths    map[string]string
	commands []common.Command
	output   []byte
	err      error
	outputs  map[string][]byte
	errors   map[string]error
}

func (r *fakeRunner) LookPath(file string) (string, error) {
	if path, ok := r.paths[file]; ok {
		return path, nil
	}
	return "", os.ErrNotExist
}

func (r *fakeRunner) Run(_ context.Context, command common.Command) error {
	r.commands = append(r.commands, command)
	return nil
}

func (r *fakeRunner) Output(_ context.Context, command common.Command) ([]byte, error) {
	r.commands = append(r.commands, command)
	key := command.Name + " " + strings.Join(command.Args, " ")
	if err, ok := r.errors[key]; ok {
		return r.outputs[key], err
	}
	if output, ok := r.outputs[key]; ok {
		return output, nil
	}
	return r.output, r.err
}

type fakeInstallTarget struct {
	files    []string
	contents map[string]string
	commands []string
}

func (t *fakeInstallTarget) InstallFile(_ context.Context, source, destination string, _ os.FileMode) error {
	t.files = append(t.files, source+" -> "+destination)
	return nil
}

func (t *fakeInstallTarget) InstallDir(_ context.Context, source, destination string) error {
	t.files = append(t.files, source+" -> "+destination)
	return nil
}

func (t *fakeInstallTarget) InstallContent(_ context.Context, content []byte, destination string, _ os.FileMode) error {
	if t.contents == nil {
		t.contents = make(map[string]string)
	}
	t.contents[destination] = string(content)
	return nil
}

func (t *fakeInstallTarget) Run(_ context.Context, name string, args ...string) error {
	t.commands = append(t.commands, strings.Join(append([]string{name}, args...), " "))
	return nil
}

func (t *fakeInstallTarget) Output(_ context.Context, name string, args ...string) ([]byte, error) {
	t.commands = append(t.commands, strings.Join(append([]string{name}, args...), " "))
	switch {
	case name == "uname":
		return []byte("x86_64\n"), nil
	case name == "cat" && len(args) == 1 && args[0] == "/etc/os-release":
		return []byte("ID=almalinux\nVERSION_ID=9.9\n"), nil
	case name == "cat" && len(args) == 1 && strings.HasSuffix(args[0], ".pub"):
		return []byte("ssh-ecdsa AAAATEST nmqctl\n"), nil
	case name == "hostname" && len(args) == 0:
		return []byte("nmq-node\n"), nil
	case name == "hostname" && len(args) == 1 && args[0] == "-I":
		return []byte("10.0.0.1\n"), nil
	case name == "ssh-keyscan":
		return []byte("host ssh-ed25519 AAAAHOST\n"), nil
	default:
		return nil, nil
	}
}

func (t *fakeInstallTarget) Close() error { return nil }

func TestParseRQLiteAddressesDefaultsToOneLocalNode(t *testing.T) {
	nodes, err := parseRQLiteAddresses("")
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 1 || nodes[0].HTTPAddress != "127.0.0.1:4001" || nodes[0].RaftAddress != "127.0.0.1:4002" {
		t.Fatalf("nodes = %#v", nodes)
	}
	if nodes[0].ExplicitHost {
		t.Fatal("default node must be treated as a local installation")
	}
}

func TestDefaultBinarySourcesUseInstalledWorkDir(t *testing.T) {
	nmqOptions := nmqInstallOptions{workDir: defaultInstallWorkDir, remoteDir: defaultInstallWorkDir + "/", runUser: "root", ssh: sshInstallOptions{port: defaultSSHPort}}
	if err := normalizeNMQInstallOptions(&nmqOptions); err != nil {
		t.Fatal(err)
	}
	if nmqOptions.binary != filepath.FromSlash("/home/nmq/bin/nmq") || nmqOptions.nmqctlBinary != filepath.FromSlash("/home/nmq/bin/nmqctl") ||
		nmqOptions.rqliteBinary != filepath.FromSlash("/home/nmq/bin/rqlite") || nmqOptions.rqlitedBinary != filepath.FromSlash("/home/nmq/bin/rqlited") {
		t.Fatalf("NMQ defaults = %q, %q, %q, %q", nmqOptions.binary, nmqOptions.nmqctlBinary, nmqOptions.rqliteBinary, nmqOptions.rqlitedBinary)
	}

	rqliteOptions := rqliteInstallOptions{workDir: defaultInstallWorkDir, dataDir: defaultRQLiteDataDir, runUser: "root", sshPort: defaultSSHPort}
	if err := normalizeRQLiteInstallOptions(&rqliteOptions); err != nil {
		t.Fatal(err)
	}
	if rqliteOptions.rqliteBinary != filepath.FromSlash("/home/nmq/bin/rqlite") || rqliteOptions.rqlitedBinary != filepath.FromSlash("/home/nmq/bin/rqlited") {
		t.Fatalf("rqlite defaults = %q, %q", rqliteOptions.rqliteBinary, rqliteOptions.rqlitedBinary)
	}
}

func TestParseRQLiteAddressesReusesHTTPHostForRaft(t *testing.T) {
	nodes, err := parseRQLiteAddresses("10.161.40.80:4001;:4002")
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 1 || nodes[0].HTTPAddress != "10.161.40.80:4001" || nodes[0].RaftAddress != "10.161.40.80:4002" || !nodes[0].ExplicitHost {
		t.Fatalf("nodes = %#v", nodes)
	}
}

func TestValidateRQLiteClusterRequiresExplicitIPsAndCredentials(t *testing.T) {
	nodes, err := parseRQLiteAddresses(":4001;:4002,:4003;:4004")
	if err != nil {
		t.Fatal(err)
	}
	if err := validateRQLiteClusterOptions(nodes, rqliteInstallOptions{sshUsers: []string{"root"}, sshPasswords: []string{"secret"}}); err == nil {
		t.Fatal("expected implicit local addresses to be rejected for a cluster")
	}

	nodes, err = parseRQLiteAddresses("10.0.0.1:4001;:4002,10.0.0.2:4001;:4002")
	if err != nil {
		t.Fatal(err)
	}
	if err := validateRQLiteClusterOptions(nodes, rqliteInstallOptions{}); err == nil {
		t.Fatal("expected missing SSH credentials to be rejected")
	}
	if err := validateRQLiteClusterOptions(nodes, rqliteInstallOptions{sshUsers: []string{"root"}, sshPasswords: []string{"secret"}}); err != nil {
		t.Fatalf("shared credentials should be accepted: %v", err)
	}

	nodes, err = parseRQLiteAddresses("10.0.0.1:4001;:4002,10.0.0.1:4003;:4004")
	if err != nil {
		t.Fatal(err)
	}
	if err := validateRQLiteClusterOptions(nodes, rqliteInstallOptions{sshUsers: []string{"root"}, sshPasswords: []string{"secret"}}); err == nil {
		t.Fatal("expected same-host multi-instance installation to be rejected")
	}
}

func TestInstallNMQCopiesAllRuntimeBinaries(t *testing.T) {
	fixture := createInstallFixture(t)
	runner := &fakeRunner{paths: map[string]string{}, outputs: passwordlessSSHTestOutputs()}
	var output bytes.Buffer
	installer := &Installer{out: &output, runner: runner, remoteFactory: newRemoteInstallTarget}
	opts := nmqInstallOptions{
		scriptDir:      fixture,
		binary:         filepath.Join(fixture, "bin", "nmq"),
		nmqctlBinary:   filepath.Join(fixture, "bin", "nmqctl"),
		rqliteBinary:   filepath.Join(fixture, "bin", "rqlite"),
		rqlitedBinary:  filepath.Join(fixture, "bin", "rqlited"),
		rqliteTemplate: filepath.Join(fixture, "systemctl", "rqlite@.service.tmpl"),
		workDir:        defaultInstallWorkDir,
		remoteDir:      defaultInstallWorkDir + "/",
		runUser:        "root",
		noStart:        true,
		ssh:            sshInstallOptions{port: defaultSSHPort},
	}
	if err := installer.InstallNMQ(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
	commands := commandsText(runner.commands)
	for _, expected := range []string{
		filepath.Join(fixture, "bin", "nmq") + " /home/nmq/bin/nmq",
		filepath.Join(fixture, "bin", "nmqctl") + " /home/nmq/bin/nmqctl",
		filepath.Join(fixture, "bin", "rqlite") + " /home/nmq/bin/rqlite",
		filepath.Join(fixture, "bin", "rqlited") + " /home/nmq/bin/rqlited",
		filepath.Join(fixture, "systemctl", "rqlite@.service.tmpl") + " /home/nmq/systemctl/rqlite@.service.tmpl",
		"systemctl enable nmq.service",
		"authorized_keys",
		"BatchMode=yes",
	} {
		if !strings.Contains(commands, expected) {
			t.Fatalf("commands do not contain %q:\n%s", expected, commands)
		}
	}
	if strings.Contains(commands, "systemctl restart") {
		t.Fatalf("--no-start restarted the service:\n%s", commands)
	}
	setupIndex := strings.Index(commands, "install -d -m 0700 /root/.ssh")
	enableIndex := strings.Index(commands, "systemctl enable nmq.service")
	if setupIndex < 0 || enableIndex < 0 || setupIndex > enableIndex {
		t.Fatalf("passwordless SSH must be configured before enabling NMQ:\n%s", commands)
	}
}

func TestNMQInstallRejectsNonRootServiceUser(t *testing.T) {
	opts := nmqInstallOptions{workDir: defaultInstallWorkDir, remoteDir: defaultInstallWorkDir + "/", runUser: "nmq", ssh: sshInstallOptions{port: defaultSSHPort}}
	err := normalizeNMQInstallOptions(&opts)
	if err == nil || !strings.Contains(err.Error(), "must be root") {
		t.Fatalf("error = %v", err)
	}
}

func TestConfigurePasswordlessSSHUsesStructuredCommands(t *testing.T) {
	target := &fakeInstallTarget{}
	if err := configurePasswordlessSSH(context.Background(), target, 22); err != nil {
		t.Fatal(err)
	}
	commands := strings.Join(target.commands, "\n")
	for _, expected := range []string{"install -d -m 0700 /root/.ssh", "uname -m", "cat /etc/os-release", "ssh-keyscan -T 5 -p 22", "BatchMode=yes"} {
		if !strings.Contains(commands, expected) {
			t.Errorf("commands do not contain %q:\n%s", expected, commands)
		}
	}
	if strings.Contains(commands, "/bin/sh -c") {
		t.Fatalf("passwordless SSH setup must not execute an embedded shell script:\n%s", commands)
	}
	if got := target.contents["/root/.ssh/authorized_keys"]; got != "ssh-ecdsa AAAATEST nmqctl\n" {
		t.Fatalf("authorized_keys = %q", got)
	}
}

func TestDetectSSHKeySpecMatchesLegacyDPPolicy(t *testing.T) {
	tests := []struct {
		name, arch, osRelease, keyType, path string
	}{
		{name: "Alma 9 x86", arch: "x86_64\n", osRelease: "ID=almalinux\nVERSION_ID=9.9\n", keyType: "ecdsa", path: "/root/.ssh/id_ecdsa"},
		{name: "Alma 8 x86", arch: "x86_64\n", osRelease: "ID=almalinux\nVERSION_ID=8.10\n", keyType: "rsa", path: "/root/.ssh/id_rsa"},
		{name: "ARM", arch: "aarch64\n", osRelease: "ID=almalinux\nVERSION_ID=9.9\n", keyType: "rsa", path: "/root/.ssh/id_rsa"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			target := &fakeOutputTarget{outputs: map[string][]byte{"uname -m": []byte(test.arch), "cat /etc/os-release": []byte(test.osRelease)}}
			spec, err := detectSSHKeySpec(context.Background(), target)
			if err != nil {
				t.Fatal(err)
			}
			if spec.keyType != test.keyType || spec.privateKey != test.path {
				t.Fatalf("spec = %+v", spec)
			}
		})
	}
}

type fakeOutputTarget struct {
	fakeInstallTarget
	outputs map[string][]byte
}

func (t *fakeOutputTarget) Output(_ context.Context, name string, args ...string) ([]byte, error) {
	return t.outputs[name+" "+strings.Join(args, " ")], nil
}

func passwordlessSSHTestOutputs() map[string][]byte {
	return map[string][]byte{
		"uname -m":                            []byte("x86_64\n"),
		"cat /etc/os-release":                 []byte("ID=almalinux\nVERSION_ID=9.9\n"),
		"cat /root/.ssh/id_ecdsa.pub":         []byte("ssh-ecdsa AAAATEST nmqctl\n"),
		"hostname ":                           []byte("nmq-node\n"),
		"hostname -I":                         []byte("10.0.0.1\n"),
		"ssh-keyscan -T 5 -p 22 -H 127.0.0.1": []byte("host ssh-ed25519 AAAAHOST\n"),
		"ssh-keyscan -T 5 -p 22 -H localhost": []byte("host ssh-ed25519 AAAAHOST\n"),
		"ssh-keyscan -T 5 -p 22 -H nmq-node":  []byte("host ssh-ed25519 AAAAHOST\n"),
		"ssh-keyscan -T 5 -p 22 -H 10.0.0.1":  []byte("host ssh-ed25519 AAAAHOST\n"),
	}
}

func TestRepositoryInstallScriptPassesAllRuntimeBinaries(t *testing.T) {
	scriptPath := filepath.Join("..", "..", "..", "manifest", "systemctl", "install.sh")
	content, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatal(err)
	}
	script := string(content)
	for _, expected := range []string{
		`--bin "$SCRIPT_DIR/bin/nmq"`,
		`--nmqctl-bin "$SCRIPT_DIR/bin/nmqctl"`,
		`--rqlite-bin "$SCRIPT_DIR/bin/rqlite"`,
		`--rqlited-bin "$SCRIPT_DIR/bin/rqlited"`,
		`--rqlite-template "$SCRIPT_DIR/systemctl/rqlite@.service.tmpl"`,
	} {
		if !strings.Contains(script, expected) {
			t.Errorf("install.sh does not contain %s", expected)
		}
	}
}

func TestLocalInstallCommandErrorIncludesOutput(t *testing.T) {
	runner := &fakeRunner{output: []byte("operation not permitted\n"), err: errors.New("exit status 1")}
	target := &localInstallTarget{runner: runner}
	err := target.Run(context.Background(), "/bin/sh", "-c", "failing command")
	if err == nil || !strings.Contains(err.Error(), "operation not permitted") {
		t.Fatalf("error = %v", err)
	}
}

func TestInstallRQLiteLocalAlwaysUsesOneInstance(t *testing.T) {
	fixture := createInstallFixture(t)
	runner := &fakeRunner{paths: map[string]string{}}
	var output bytes.Buffer
	installer := &Installer{out: &output, runner: runner, remoteFactory: newRemoteInstallTarget}
	opts := rqliteInstallOptions{
		scriptDir: fixture, workDir: defaultInstallWorkDir, dataDir: defaultRQLiteDataDir,
		rqliteBinary: filepath.Join(fixture, "bin", "rqlite"), rqlitedBinary: filepath.Join(fixture, "bin", "rqlited"),
		runUser: "root", addresses: ":4101;:4102", noStart: false, sshPort: defaultSSHPort,
	}
	if err := installer.InstallRQLite(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
	commands := commandsText(runner.commands)
	for _, expected := range []string{
		filepath.Join(fixture, "bin", "rqlite") + " /home/nmq/bin/rqlite",
		filepath.Join(fixture, "bin", "rqlited") + " /home/nmq/bin/rqlited",
		"systemctl enable rqlite@1.service",
		"systemctl restart rqlite@1.service",
		"systemctl is-active --quiet 'rqlite@1.service'",
		"journalctl -u 'rqlite@1.service' -n 80 --no-pager",
		"systemctl stop 'rqlite@1.service'",
		"rm -rf -- /home/nmq/data/n1",
	} {
		if !strings.Contains(commands, expected) {
			t.Fatalf("commands do not contain %q:\n%s", expected, commands)
		}
	}
	if strings.Contains(commands, "rqlite@2.service") {
		t.Fatalf("local installation created more than one instance:\n%s", commands)
	}
	if !strings.Contains(commands, "install -d /home/nmq/data\n") || !strings.Contains(commands, "install -d /home/nmq/data/n1") {
		t.Fatalf("rqlite data directories were not created with scoped ownership:\n%s", commands)
	}
	if strings.Contains(commands, "useradd") || strings.Contains(commands, "-o rqlite") || strings.Contains(commands, "-g rqlite") {
		t.Fatalf("rqlite installation must run as root without creating a system user:\n%s", commands)
	}
	for _, step := range []string{"install mode: remove existing node data", "install rqlited server", "verify service remains active"} {
		if !strings.Contains(output.String(), step) {
			t.Fatalf("installer output does not contain %q:\n%s", step, output.String())
		}
	}
}

func TestInstallRQLiteUpdatePreservesExistingNodeData(t *testing.T) {
	fixture := createInstallFixture(t)
	runner := &fakeRunner{paths: map[string]string{}}
	var output bytes.Buffer
	installer := &Installer{out: &output, runner: runner, remoteFactory: newRemoteInstallTarget}
	opts := rqliteInstallOptions{
		scriptDir: fixture, workDir: defaultInstallWorkDir, dataDir: defaultRQLiteDataDir,
		rqliteBinary: filepath.Join(fixture, "bin", "rqlite"), rqlitedBinary: filepath.Join(fixture, "bin", "rqlited"),
		runUser: "root", mode: rqliteModeUpdate, addresses: ":4101;:4102", noStart: true, sshPort: defaultSSHPort,
	}
	if err := installer.InstallRQLite(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
	commands := commandsText(runner.commands)
	if strings.Contains(commands, "rm -rf -- /home/nmq/data/n1") {
		t.Fatalf("update mode removed existing node data:\n%s", commands)
	}
	if !strings.Contains(commands, "node data exists, skip create: /home/nmq/data/n1") {
		t.Fatalf("update mode did not check and preserve node data:\n%s", commands)
	}
	if !strings.Contains(output.String(), "update mode: preserve existing node data") {
		t.Fatalf("update mode step was not reported:\n%s", output.String())
	}
}

func TestRQLiteInstallRejectsUnknownMode(t *testing.T) {
	opts := rqliteInstallOptions{workDir: defaultInstallWorkDir, dataDir: defaultRQLiteDataDir, runUser: "root", mode: "replace", sshPort: defaultSSHPort}
	if err := normalizeRQLiteInstallOptions(&opts); err == nil || !strings.Contains(err.Error(), "mode") {
		t.Fatalf("error = %v", err)
	}
}

func TestRQLiteInstallRejectsNonRootServiceUser(t *testing.T) {
	opts := rqliteInstallOptions{workDir: defaultInstallWorkDir, dataDir: defaultRQLiteDataDir, runUser: "rqlite", sshPort: defaultSSHPort}
	if err := normalizeRQLiteInstallOptions(&opts); err == nil || !strings.Contains(err.Error(), "must be root") {
		t.Fatalf("error = %v", err)
	}
}

func TestInstallRQLiteClusterRendersJoinAndPerNodeUnits(t *testing.T) {
	fixture := createInstallFixture(t)
	var targets []*fakeInstallTarget
	var connections []sshInstallOptions
	installer := &Installer{
		out:    &bytes.Buffer{},
		runner: &fakeRunner{},
		remoteFactory: func(options sshInstallOptions, _ io.Writer) (installTarget, error) {
			target := &fakeInstallTarget{}
			targets = append(targets, target)
			connections = append(connections, options)
			return target, nil
		},
	}
	opts := rqliteInstallOptions{
		scriptDir: fixture, workDir: defaultInstallWorkDir, dataDir: defaultRQLiteDataDir, runUser: "root",
		rqliteBinary: filepath.Join(fixture, "bin", "rqlite"), rqlitedBinary: filepath.Join(fixture, "bin", "rqlited"),
		addresses: "10.0.0.1:4001;:4002,10.0.0.2:4001;:4002", noStart: true, sshPort: defaultSSHPort,
		sshUsers: []string{"root"}, sshPasswords: []string{"secret"}, trustUnknownHost: true,
	}
	if err := installer.InstallRQLite(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
	if len(targets) != 2 || connections[0].host != "10.0.0.1" || connections[1].host != "10.0.0.2" {
		t.Fatalf("connections = %#v", connections)
	}
	firstUnit := targets[0].contents["/etc/systemd/system/rqlite@.service"]
	secondUnit := targets[1].contents["/etc/systemd/system/rqlite@.service"]
	if strings.Contains(firstUnit, " -join ") {
		t.Fatalf("first node must not join itself:\n%s", firstUnit)
	}
	for _, expected := range []string{"-node-id 2", "-http-addr 10.0.0.2:4001", "-raft-addr 10.0.0.2:4002", "-join 10.0.0.1:4002"} {
		if !strings.Contains(secondUnit, expected) {
			t.Fatalf("second unit does not contain %q:\n%s", expected, secondUnit)
		}
	}
	if _, ok := targets[1].contents["/etc/systemd/system/rqlite@2.service"]; !ok {
		t.Fatal("node-specific rqlite unit was not installed")
	}
}

func TestRepositorySystemdTemplatesRender(t *testing.T) {
	templateDir := filepath.Join("..", "..", "..", "manifest", "systemctl")
	nmqUnit, err := renderUnitTemplate(filepath.Join(templateDir, "nmq.service.tmpl"), nmqUnitTemplateData{
		RunUser: "root", WorkDir: "/home/nmq", RemoteDir: "/home/nmq/", BinaryPath: "/home/nmq/bin/nmq",
		ConfigPath: "/home/nmq/config/nmq.yaml", LogDir: "/var/log/nmq", ServiceName: "nmq",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(nmqUnit), "ExecStart=/home/nmq/bin/nmq dpproxy") {
		t.Fatalf("unexpected NMQ unit:\n%s", nmqUnit)
	}
	if strings.Contains(string(nmqUnit), "ProtectSystem=") || strings.Contains(string(nmqUnit), "ReadWritePaths=") {
		t.Fatalf("NMQ host-maintenance unit must not restrict system paths:\n%s", nmqUnit)
	}

	rqliteUnit, err := renderUnitTemplate(filepath.Join(templateDir, "rqlite@.service.tmpl"), rqliteUnitTemplateData{
		RunUser: "root", BinaryPath: "/home/nmq/bin/rqlited", DataDir: "/home/nmq/data", NodeID: 2,
		HTTPAddress: "10.0.0.2:4001", RaftAddress: "10.0.0.2:4002", JoinAddress: "10.0.0.1:4002",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"User=root", "Group=root", "Environment=DATA_ROOT=/home/nmq/data", "-node-id 2", "-join 10.0.0.1:4002", "${DATA_ROOT}/n%i"} {
		if !strings.Contains(string(rqliteUnit), expected) {
			t.Fatalf("rqlite unit does not contain %q:\n%s", expected, rqliteUnit)
		}
	}
	if strings.Contains(string(rqliteUnit), "ExecStartPre=") {
		t.Fatalf("rqlite unit must not manage node data directories:\n%s", rqliteUnit)
	}
}

func createInstallFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, directory := range []string{"bin", "config", "systemctl"} {
		if err := os.MkdirAll(filepath.Join(root, directory), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"bin/nmq": "nmq", "bin/nmqctl": "nmqctl", "bin/rqlite": "rqlite", "bin/rqlited": "rqlited", "config/nmq.yaml": "server: {}",
		"systemctl/nmq.service.tmpl":     "ExecStart={{.BinaryPath}} --config.file={{.ConfigPath}}\nUser={{.RunUser}}\n",
		"systemctl/rqlite@.service.tmpl": "ExecStart={{.BinaryPath}} -node-id {{.NodeID}} -http-addr {{.HTTPAddress}} -raft-addr {{.RaftAddress}}{{if .JoinAddress}} -join {{.JoinAddress}}{{end}} {{.DataDir}}/n%i\n",
	}
	for relative, content := range files {
		filename := filepath.Join(root, filepath.FromSlash(relative))
		if err := os.WriteFile(filename, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func commandsText(commands []common.Command) string {
	var lines []string
	for _, command := range commands {
		lines = append(lines, fmt.Sprintf("%s %s", command.Name, strings.Join(command.Args, " ")))
	}
	return strings.Join(lines, "\n")
}
