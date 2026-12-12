package install

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/andrewbytecoder/nmq/pkg/remoter"
	"github.com/andrewbytecoder/nmq/plugins/nmqctl/internal/common"
	"github.com/spf13/cobra"
)

const (
	defaultInstallWorkDir = "/home/nmq"
	defaultRQLiteDataDir  = "/home/nmq/data"
	defaultSSHPort        = 22
	rqliteModeInstall     = "install"
	rqliteModeUpdate      = "update"
)

type sshInstallOptions struct {
	host                 string
	port                 int
	user                 string
	password             string
	privateKey           string
	privateKeyPassphrase string
	knownHosts           string
	trustUnknownHost     bool
}

type nmqInstallOptions struct {
	scriptDir      string
	binary         string
	nmqctlBinary   string
	rqliteBinary   string
	rqlitedBinary  string
	rqliteTemplate string
	config         string
	template       string
	workDir        string
	remoteDir      string
	runUser        string
	noStart        bool
	ssh            sshInstallOptions
}

type rqliteInstallOptions struct {
	scriptDir        string
	rqliteBinary     string
	rqlitedBinary    string
	template         string
	workDir          string
	dataDir          string
	runUser          string
	mode             string
	addresses        string
	noStart          bool
	sshPort          int
	sshUsers         []string
	sshPasswords     []string
	knownHosts       string
	trustUnknownHost bool
}

type rqliteNode struct {
	ID           int
	HTTPAddress  string
	RaftAddress  string
	Host         string
	ExplicitHost bool
	JoinAddress  string
}

type nmqUnitTemplateData struct {
	RunUser     string
	WorkDir     string
	RemoteDir   string
	BinaryPath  string
	ConfigPath  string
	LogDir      string
	ServiceName string
}

type rqliteUnitTemplateData struct {
	RunUser     string
	BinaryPath  string
	DataDir     string
	NodeID      int
	HTTPAddress string
	RaftAddress string
	JoinAddress string
}

type installTarget interface {
	InstallFile(context.Context, string, string, os.FileMode) error
	InstallDir(context.Context, string, string) error
	InstallContent(context.Context, []byte, string, os.FileMode) error
	Run(context.Context, string, ...string) error
	Output(context.Context, string, ...string) ([]byte, error)
	Close() error
}

type remoteTargetFactory func(sshInstallOptions, io.Writer) (installTarget, error)

type Installer struct {
	out           io.Writer
	runner        Runner
	remoteFactory remoteTargetFactory
}

type commandDependencies struct {
	runner common.Runner
}

type Command = common.Command
type Runner = common.Runner

func NewCommand() *cobra.Command { return newInstallCommand(commandDependencies{}) }

func newInstallCommand(deps commandDependencies) *cobra.Command {
	cmd := &cobra.Command{Use: "install", Short: "Install NMQ, rqlite, or GUI services"}
	cmd.AddCommand(newInstallNMQCommand(deps), newInstallRQLiteCommand(deps), newInstallGUICommand(deps))
	return cmd
}

func newInstallNMQCommand(deps commandDependencies) *cobra.Command {
	opts := &nmqInstallOptions{}
	cmd := &cobra.Command{
		Use:   "nmq",
		Short: "Install NMQ locally or on one SSH host",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return newInstaller(cmd, deps).InstallNMQ(cmd.Context(), *opts)
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&opts.scriptDir, "script-dir", "", "package root (inferred from the nmqctl executable location)")
	flags.StringVar(&opts.binary, "bin", "", "nmq source binary (defaults to /home/nmq/bin/nmq)")
	flags.StringVar(&opts.nmqctlBinary, "nmqctl-bin", "", "nmqctl source binary (defaults to /home/nmq/bin/nmqctl)")
	flags.StringVar(&opts.rqliteBinary, "rqlite-bin", "", "rqlite source binary (defaults to /home/nmq/bin/rqlite)")
	flags.StringVar(&opts.rqlitedBinary, "rqlited-bin", "", "rqlited source binary (defaults to /home/nmq/bin/rqlited)")
	flags.StringVar(&opts.rqliteTemplate, "rqlite-template", "", "rqlite systemd template (defaults to <script-dir>/systemctl/rqlite@.service.tmpl)")
	flags.StringVar(&opts.config, "config", "", "NMQ config source (defaults to <script-dir>/config/nmq.yaml)")
	flags.StringVar(&opts.template, "template", "", "systemd Go template (defaults to <script-dir>/systemctl/nmq.service.tmpl)")
	flags.StringVar(&opts.workDir, "work-dir", defaultInstallWorkDir, "absolute NMQ runtime directory")
	flags.StringVar(&opts.remoteDir, "remote-work-dir", defaultInstallWorkDir+"/", "value passed as --remoter.work.dir")
	flags.StringVar(&opts.runUser, "user", "root", "systemd service user and group (must be root)")
	flags.BoolVar(&opts.noStart, "no-start", false, "install and enable without starting the service")
	addSSHFlags(flags, &opts.ssh)
	return cmd
}

func newInstallRQLiteCommand(deps commandDependencies) *cobra.Command {
	opts := &rqliteInstallOptions{}
	cmd := &cobra.Command{
		Use:   "rqlite",
		Short: "Install one local rqlite node or a multi-host rqlite cluster",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return newInstaller(cmd, deps).InstallRQLite(cmd.Context(), *opts)
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&opts.scriptDir, "script-dir", "", "package root (inferred from the nmqctl executable location)")
	flags.StringVar(&opts.rqliteBinary, "rqlite-bin", "", "rqlite source binary (defaults to /home/nmq/bin/rqlite)")
	flags.StringVar(&opts.rqlitedBinary, "rqlited-bin", "", "rqlited source binary (defaults to /home/nmq/bin/rqlited)")
	flags.StringVar(&opts.template, "template", "", "systemd Go template (defaults to <script-dir>/systemctl/rqlite@.service.tmpl)")
	flags.StringVar(&opts.workDir, "work-dir", defaultInstallWorkDir, "absolute NMQ runtime directory")
	flags.StringVar(&opts.dataDir, "data-dir", defaultRQLiteDataDir, "rqlite data root")
	flags.StringVar(&opts.runUser, "user", "root", "systemd service user and group")
	flags.StringVar(&opts.mode, "mode", rqliteModeInstall, "data handling mode: install deletes and recreates node data; update preserves existing node data")
	flags.StringVar(&opts.addresses, "address", "", "comma-separated nodes in HTTP;Raft form, for example 10.0.0.1:4001;:4002,10.0.0.2:4001;:4002")
	flags.StringVar(&opts.addresses, "addresses", "", "alias for --address")
	cmd.MarkFlagsMutuallyExclusive("address", "addresses")
	flags.BoolVar(&opts.noStart, "no-start", false, "install and enable without starting the service")
	flags.IntVar(&opts.sshPort, "ssh-port", defaultSSHPort, "SSH port used for every cluster node")
	flags.StringArrayVar(&opts.sshUsers, "ssh-user", nil, "SSH user for cluster nodes; repeat per node or specify once for all nodes")
	flags.StringArrayVar(&opts.sshPasswords, "ssh-password", nil, "SSH password for cluster nodes; repeat per node or specify once for all nodes")
	flags.StringVar(&opts.knownHosts, "known-hosts", "", "SSH known_hosts file")
	flags.BoolVar(&opts.trustUnknownHost, "trust-unknown-host", true, "trust and persist an SSH host key on first connection")
	return cmd
}

func addSSHFlags(flags interface {
	StringVar(*string, string, string, string)
	IntVar(*int, string, int, string)
	BoolVar(*bool, string, bool, string)
}, opts *sshInstallOptions) {
	flags.StringVar(&opts.host, "ssh-host", "", "install on this SSH host instead of locally")
	flags.IntVar(&opts.port, "ssh-port", defaultSSHPort, "SSH port")
	flags.StringVar(&opts.user, "ssh-user", "", "SSH user")
	flags.StringVar(&opts.password, "ssh-password", "", "SSH password")
	flags.StringVar(&opts.privateKey, "ssh-key", "", "SSH private key path")
	flags.StringVar(&opts.privateKeyPassphrase, "ssh-key-passphrase", "", "SSH private key passphrase")
	flags.StringVar(&opts.knownHosts, "known-hosts", "", "SSH known_hosts file")
	flags.BoolVar(&opts.trustUnknownHost, "trust-unknown-host", true, "trust and persist the SSH host key on first connection")
}

func newInstaller(cmd *cobra.Command, deps commandDependencies) *Installer {
	runner := deps.runner
	if runner == nil {
		runner = common.NewExecRunner(cmd.OutOrStdout())
	}
	return &Installer{out: cmd.OutOrStdout(), runner: runner, remoteFactory: newRemoteInstallTarget}
}

func (i *Installer) InstallNMQ(ctx context.Context, opts nmqInstallOptions) error {
	if err := normalizeNMQInstallOptions(&opts); err != nil {
		return err
	}
	for label, source := range map[string]string{
		"nmq binary": opts.binary, "nmqctl binary": opts.nmqctlBinary,
		"rqlite binary": opts.rqliteBinary, "rqlited binary": opts.rqlitedBinary,
		"NMQ config": opts.config, "NMQ systemd template": opts.template,
		"rqlite systemd template": opts.rqliteTemplate,
	} {
		if err := requireRegularFile(label, source); err != nil {
			return err
		}
	}
	unit, err := renderUnitTemplate(opts.template, nmqUnitTemplateData{
		RunUser: opts.runUser, WorkDir: opts.workDir, RemoteDir: opts.remoteDir,
		BinaryPath: path.Join(opts.workDir, "bin/nmq"), ConfigPath: path.Join(opts.workDir, "config/nmq.yaml"),
		LogDir: "/var/log/nmq", ServiceName: "nmq",
	})
	if err != nil {
		return err
	}
	target, err := i.target(opts.ssh)
	if err != nil {
		return err
	}
	defer target.Close()
	if err := configurePasswordlessSSH(ctx, target, opts.ssh.port); err != nil {
		return fmt.Errorf("configure root passwordless SSH: %w", err)
	}

	if err := target.Run(ctx, "install", "-d", path.Join(opts.workDir, "bin"), path.Join(opts.workDir, "config"), path.Join(opts.workDir, "data"), path.Join(opts.workDir, "systemctl"), opts.remoteDir, "/var/log/nmq"); err != nil {
		return err
	}
	if err := target.InstallFile(ctx, opts.binary, path.Join(opts.workDir, "bin/nmq"), 0o755); err != nil {
		return err
	}
	if err := target.InstallFile(ctx, opts.nmqctlBinary, path.Join(opts.workDir, "bin/nmqctl"), 0o755); err != nil {
		return err
	}
	if err := target.InstallFile(ctx, opts.rqliteBinary, path.Join(opts.workDir, "bin/rqlite"), 0o755); err != nil {
		return err
	}
	if err := target.InstallFile(ctx, opts.rqlitedBinary, path.Join(opts.workDir, "bin/rqlited"), 0o755); err != nil {
		return err
	}
	if err := target.InstallFile(ctx, opts.config, path.Join(opts.workDir, "config/nmq.yaml"), 0o644); err != nil {
		return err
	}
	if err := target.InstallFile(ctx, opts.template, path.Join(opts.workDir, "systemctl/nmq.service.tmpl"), 0o644); err != nil {
		return err
	}
	if err := target.InstallFile(ctx, opts.rqliteTemplate, path.Join(opts.workDir, "systemctl/rqlite@.service.tmpl"), 0o644); err != nil {
		return err
	}
	if err := target.InstallContent(ctx, unit, "/etc/systemd/system/nmq.service", 0o644); err != nil {
		return err
	}
	if err := enableService(ctx, target, "nmq.service", opts.noStart); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(i.out, "NMQ installed in %s%s\n", opts.workDir, targetDescription(opts.ssh.host))
	return nil
}

func configurePasswordlessSSH(ctx context.Context, target installTarget, port int) error {
	const sshDir = "/root/.ssh"
	if err := target.Run(ctx, "install", "-d", "-m", "0700", sshDir); err != nil {
		return fmt.Errorf("create SSH directory: %w", err)
	}

	spec, err := detectSSHKeySpec(ctx, target)
	if err != nil {
		return err
	}
	publicKey, err := ensureSSHKeyPair(ctx, target, spec)
	if err != nil {
		return err
	}
	if spec.keyType == "ecdsa" {
		exists, err := targetPathExists(ctx, target, path.Join(sshDir, "id_rsa"))
		if err != nil {
			return err
		}
		if !exists {
			if err := target.Run(ctx, "ln", "-s", "id_ecdsa", path.Join(sshDir, "id_rsa")); err != nil {
				return fmt.Errorf("create RSA compatibility link: %w", err)
			}
		}
	}

	if err := mergeTargetLines(ctx, target, path.Join(sshDir, "authorized_keys"), []string{publicKey}, 0o600); err != nil {
		return fmt.Errorf("authorize SSH public key: %w", err)
	}
	hostKeys, err := collectKnownHostKeys(ctx, target, port)
	if err != nil {
		return err
	}
	if err := mergeTargetLines(ctx, target, path.Join(sshDir, "known_hosts"), hostKeys, 0o600); err != nil {
		return fmt.Errorf("write SSH known hosts: %w", err)
	}
	_ = target.Run(ctx, "restorecon", "-RF", sshDir)

	if err := target.Run(ctx, "ssh", "-p", strconv.Itoa(port), "-o", "BatchMode=yes", "-o", "PasswordAuthentication=no",
		"-o", "StrictHostKeyChecking=yes", "-o", "ConnectTimeout=10", "root@127.0.0.1", "true"); err != nil {
		return fmt.Errorf("verify root passwordless SSH: %w", err)
	}
	return nil
}

type sshKeySpec struct {
	privateKey string
	keyType    string
	bits       string
}

func detectSSHKeySpec(ctx context.Context, target installTarget) (sshKeySpec, error) {
	archOutput, err := target.Output(ctx, "uname", "-m")
	if err != nil {
		return sshKeySpec{}, fmt.Errorf("detect host architecture: %w", err)
	}
	osRelease, err := target.Output(ctx, "cat", "/etc/os-release")
	if err != nil {
		return sshKeySpec{}, fmt.Errorf("read operating system release: %w", err)
	}
	arch := strings.ToLower(strings.TrimSpace(string(archOutput)))
	almaMajor := almaLinuxMajor(string(osRelease))
	if almaMajor > 0 && almaMajor < 9 {
		return sshKeySpec{privateKey: "/root/.ssh/id_rsa", keyType: "rsa"}, nil
	}
	if arch == "x86_64" || arch == "amd64" {
		return sshKeySpec{privateKey: "/root/.ssh/id_ecdsa", keyType: "ecdsa", bits: "521"}, nil
	}
	return sshKeySpec{privateKey: "/root/.ssh/id_rsa", keyType: "rsa"}, nil
}

func almaLinuxMajor(osRelease string) int {
	values := make(map[string]string)
	for _, line := range strings.Split(osRelease, "\n") {
		key, value, ok := strings.Cut(line, "=")
		if ok {
			values[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	if !strings.Contains(strings.ToLower(values["ID"]), "alma") {
		return 0
	}
	major, _ := strconv.Atoi(strings.SplitN(values["VERSION_ID"], ".", 2)[0])
	return major
}

func ensureSSHKeyPair(ctx context.Context, target installTarget, spec sshKeySpec) (string, error) {
	exists, err := targetPathHasContent(ctx, target, spec.privateKey)
	if err != nil {
		return "", err
	}
	if !exists {
		args := []string{"-q", "-m", "PEM", "-t", spec.keyType}
		if spec.bits != "" {
			args = append(args, "-b", spec.bits)
		}
		args = append(args, "-N", "", "-f", spec.privateKey)
		if err := target.Run(ctx, "ssh-keygen", args...); err != nil {
			return "", fmt.Errorf("generate %s SSH key: %w", spec.keyType, err)
		}
	}
	if err := target.Run(ctx, "chmod", "0600", spec.privateKey); err != nil {
		return "", err
	}

	publicKeyPath := spec.privateKey + ".pub"
	publicKey, err := readTargetFile(ctx, target, publicKeyPath)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(string(publicKey)) == "" {
		publicKey, err = target.Output(ctx, "ssh-keygen", "-y", "-f", spec.privateKey)
		if err != nil {
			return "", fmt.Errorf("derive SSH public key: %w", err)
		}
		if err := target.InstallContent(ctx, append(bytes.TrimSpace(publicKey), '\n'), publicKeyPath, 0o644); err != nil {
			return "", fmt.Errorf("write SSH public key: %w", err)
		}
	}
	if err := target.Run(ctx, "chmod", "0644", publicKeyPath); err != nil {
		return "", err
	}
	return strings.TrimSpace(string(publicKey)), nil
}

func collectKnownHostKeys(ctx context.Context, target installTarget, port int) ([]string, error) {
	hosts := []string{"127.0.0.1", "localhost"}
	if output, err := target.Output(ctx, "hostname"); err == nil {
		hosts = append(hosts, strings.Fields(string(output))...)
	}
	if output, err := target.Output(ctx, "hostname", "-I"); err == nil {
		hosts = append(hosts, strings.Fields(string(output))...)
	}

	seenHosts := make(map[string]struct{})
	keys := make([]string, 0)
	for _, host := range hosts {
		host = strings.TrimSpace(host)
		if host == "" {
			continue
		}
		if _, exists := seenHosts[host]; exists {
			continue
		}
		seenHosts[host] = struct{}{}
		output, err := target.Output(ctx, "ssh-keyscan", "-T", "5", "-p", strconv.Itoa(port), "-H", host)
		if err == nil {
			keys = append(keys, nonEmptyLines(output)...)
		}
	}
	if len(keys) == 0 {
		return nil, errors.New("ssh-keyscan returned no host keys")
	}
	return keys, nil
}

func mergeTargetLines(ctx context.Context, target installTarget, filename string, additions []string, mode os.FileMode) error {
	content, err := readTargetFile(ctx, target, filename)
	if err != nil {
		return err
	}
	lines := append(nonEmptyLines(content), additions...)
	seen := make(map[string]struct{}, len(lines))
	merged := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if _, exists := seen[line]; exists {
			continue
		}
		seen[line] = struct{}{}
		merged = append(merged, line)
	}
	return target.InstallContent(ctx, []byte(strings.Join(merged, "\n")+"\n"), filename, mode)
}

func nonEmptyLines(content []byte) []string {
	result := make([]string, 0)
	for _, line := range strings.Split(string(content), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			result = append(result, line)
		}
	}
	return result
}

func readTargetFile(ctx context.Context, target installTarget, filename string) ([]byte, error) {
	exists, err := targetPathExists(ctx, target, filename)
	if err != nil || !exists {
		return nil, err
	}
	content, err := target.Output(ctx, "cat", filename)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", filename, err)
	}
	return content, nil
}

func targetPathExists(ctx context.Context, target installTarget, filename string) (bool, error) {
	_, err := target.Output(ctx, "test", "-e", filename)
	return err == nil, nil
}

func targetPathHasContent(ctx context.Context, target installTarget, filename string) (bool, error) {
	_, err := target.Output(ctx, "test", "-s", filename)
	return err == nil, nil
}

func (i *Installer) InstallRQLite(ctx context.Context, opts rqliteInstallOptions) error {
	if err := normalizeRQLiteInstallOptions(&opts); err != nil {
		return err
	}
	for label, source := range map[string]string{"rqlite binary": opts.rqliteBinary, "rqlited binary": opts.rqlitedBinary, "rqlite systemd template": opts.template} {
		if err := requireRegularFile(label, source); err != nil {
			return err
		}
	}
	nodes, err := parseRQLiteAddresses(opts.addresses)
	if err != nil {
		return err
	}
	if err := validateRQLiteClusterOptions(nodes, opts); err != nil {
		return err
	}
	for index := range nodes {
		node := &nodes[index]
		if len(nodes) > 1 && node.ID > 1 {
			node.JoinAddress = nodes[0].RaftAddress
		}
		ssh := sshInstallOptions{}
		if len(nodes) > 1 {
			ssh = sshInstallOptions{
				host: node.Host, port: opts.sshPort, user: valueForNode(opts.sshUsers, index), password: valueForNode(opts.sshPasswords, index),
				knownHosts: opts.knownHosts, trustUnknownHost: opts.trustUnknownHost,
			}
		}
		if err := i.installRQLiteNode(ctx, opts, *node, ssh); err != nil {
			return fmt.Errorf("install rqlite node %d (%s): %w", node.ID, node.Host, err)
		}
	}
	return nil
}

func (i *Installer) installRQLiteNode(ctx context.Context, opts rqliteInstallOptions, node rqliteNode, ssh sshInstallOptions) error {
	step := func(name string, operation func() error) error {
		_, _ = fmt.Fprintf(i.out, "[rqlite node %d] %s\n", node.ID, name)
		if err := operation(); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return nil
	}
	unit, err := renderUnitTemplate(opts.template, rqliteUnitTemplateData{
		RunUser: opts.runUser, BinaryPath: path.Join(opts.workDir, "bin/rqlited"), DataDir: opts.dataDir,
		NodeID: node.ID, HTTPAddress: node.HTTPAddress, RaftAddress: node.RaftAddress, JoinAddress: node.JoinAddress,
	})
	if err != nil {
		return err
	}
	target, err := i.target(ssh)
	if err != nil {
		return err
	}
	defer target.Close()
	service := fmt.Sprintf("rqlite@%d.service", node.ID)
	nodeDataDir := path.Join(opts.dataDir, "n"+strconv.Itoa(node.ID))

	if err := step("create binary directory", func() error {
		return target.Run(ctx, "install", "-d", path.Join(opts.workDir, "bin"))
	}); err != nil {
		return err
	}
	if err := step("create systemd template directory", func() error {
		return target.Run(ctx, "install", "-d", path.Join(opts.workDir, "systemctl"))
	}); err != nil {
		return err
	}
	if err := step("create data root", func() error { return target.Run(ctx, "install", "-d", opts.dataDir) }); err != nil {
		return err
	}
	if err := prepareRQLiteNodeData(ctx, target, service, nodeDataDir, opts.mode, func(message string) {
		_, _ = fmt.Fprintf(i.out, "[rqlite node %d] %s\n", node.ID, message)
	}); err != nil {
		return err
	}
	if err := step("install rqlite CLI", func() error {
		return target.InstallFile(ctx, opts.rqliteBinary, path.Join(opts.workDir, "bin/rqlite"), 0o755)
	}); err != nil {
		return err
	}
	if err := step("install rqlited server", func() error {
		return target.InstallFile(ctx, opts.rqlitedBinary, path.Join(opts.workDir, "bin/rqlited"), 0o755)
	}); err != nil {
		return err
	}
	if err := step("install rqlite systemd template", func() error {
		return target.InstallFile(ctx, opts.template, path.Join(opts.workDir, "systemctl/rqlite@.service.tmpl"), 0o644)
	}); err != nil {
		return err
	}
	unitPath := fmt.Sprintf("/etc/systemd/system/rqlite@%d.service", node.ID)
	if err := step("install shared systemd unit", func() error {
		return target.InstallContent(ctx, unit, "/etc/systemd/system/rqlite@.service", 0o644)
	}); err != nil {
		return err
	}
	if err := step("install node-specific systemd unit", func() error {
		return target.InstallContent(ctx, unit, unitPath, 0o644)
	}); err != nil {
		return err
	}
	if err := step("reload systemd and restart service", func() error {
		return enableService(ctx, target, service, opts.noStart)
	}); err != nil {
		return serviceFailure(ctx, target, service, err)
	}
	if !opts.noStart {
		check := "for i in 1 2 3 4 5; do sleep 1; systemctl is-active --quiet " + shellQuote(service) +
			" || { systemctl status --no-pager -l " + shellQuote(service) +
			"; journalctl -u " + shellQuote(service) + " -n 80 --no-pager; exit 1; }; done"
		if err := step("verify service remains active", func() error {
			return target.Run(ctx, "/bin/sh", "-c", check)
		}); err != nil {
			return fmt.Errorf("verify %s startup: %w", service, err)
		}
	}
	_, _ = fmt.Fprintf(i.out, "rqlite node %d installed%s: http=%s raft=%s\n", node.ID, targetDescription(ssh.host), node.HTTPAddress, node.RaftAddress)
	return nil
}

func prepareRQLiteNodeData(ctx context.Context, target installTarget, service, nodeDataDir, mode string, report func(string)) error {
	switch mode {
	case rqliteModeInstall:
		report("install mode: stop existing service")
		if err := target.Run(ctx, "/bin/sh", "-c", "systemctl stop "+shellQuote(service)+" >/dev/null 2>&1 || true"); err != nil {
			return fmt.Errorf("stop existing %s: %w", service, err)
		}
		report("install mode: remove existing node data")
		if err := target.Run(ctx, "rm", "-rf", "--", nodeDataDir); err != nil {
			return fmt.Errorf("remove node data %s: %w", nodeDataDir, err)
		}
		report("install mode: create clean node data directory")
		if err := target.Run(ctx, "install", "-d", nodeDataDir); err != nil {
			return fmt.Errorf("create node data %s: %w", nodeDataDir, err)
		}
		return nil
	case rqliteModeUpdate:
		report("update mode: preserve existing node data")
		message := "node data exists, skip create: " + nodeDataDir
		command := "if [ -d " + shellQuote(nodeDataDir) + "]; then printf '%s\\n' " + shellQuote(message) +
			"; else install -d " + shellQuote(nodeDataDir) + "; fi"
		if err := target.Run(ctx, "/bin/sh", "-c", command); err != nil {
			return fmt.Errorf("prepare node data %s: %w", nodeDataDir, err)
		}
		return nil
	default:
		return fmt.Errorf("unsupported rqlite install mode %q", mode)
	}
}

func serviceFailure(ctx context.Context, target installTarget, service string, cause error) error {
	diagnostics := "systemctl status --no-pager -l " + shellQuote(service) +
		"; journalctl -u " + shellQuote(service) + " -n 80 --no-pager; exit 1"
	diagnosticErr := target.Run(ctx, "/bin/sh", "-c", diagnostics)
	if diagnosticErr == nil {
		return cause
	}
	return errors.Join(cause, fmt.Errorf("%s diagnostics: %w", service, diagnosticErr))
}

func (i *Installer) target(opts sshInstallOptions) (installTarget, error) {
	if strings.TrimSpace(opts.host) == "" {
		return &localInstallTarget{runner: i.runner}, nil
	}
	return i.remoteFactory(opts, i.out)
}

func normalizeNMQInstallOptions(opts *nmqInstallOptions) error {
	opts.scriptDir = resolveScriptDir(opts.scriptDir)
	opts.binary = defaultPath(opts.binary, filepath.FromSlash(defaultInstallWorkDir+"/bin/nmq"))
	opts.nmqctlBinary = defaultPath(opts.nmqctlBinary, filepath.FromSlash(defaultInstallWorkDir+"/bin/nmqctl"))
	opts.rqliteBinary = defaultPath(opts.rqliteBinary, filepath.FromSlash(defaultInstallWorkDir+"/bin/rqlite"))
	opts.rqlitedBinary = defaultPath(opts.rqlitedBinary, filepath.FromSlash(defaultInstallWorkDir+"/bin/rqlited"))
	opts.config = defaultPath(opts.config, filepath.Join(opts.scriptDir, "config", "nmq.yaml"))
	opts.template = defaultPath(opts.template, filepath.Join(opts.scriptDir, "systemctl", "nmq.service.tmpl"))
	opts.rqliteTemplate = defaultPath(opts.rqliteTemplate, filepath.Join(opts.scriptDir, "systemctl", "rqlite@.service.tmpl"))
	if err := validateInstallPath("work-dir", opts.workDir); err != nil {
		return err
	}
	if err := validateInstallPath("remote-work-dir", opts.remoteDir); err != nil {
		return err
	}
	if err := validateServiceUser(opts.runUser); err != nil {
		return err
	}
	if opts.runUser != "root" {
		return fmt.Errorf("NMQ service user must be root")
	}
	if strings.TrimSpace(opts.ssh.host) != "" {
		if strings.TrimSpace(opts.ssh.user) == "" {
			return fmt.Errorf("ssh-user is required with ssh-host")
		}
		if opts.ssh.password == "" && strings.TrimSpace(opts.ssh.privateKey) == "" {
			return fmt.Errorf("ssh-password or ssh-key is required with ssh-host")
		}
	}
	return validateSSHPort(opts.ssh.port)
}

func normalizeRQLiteInstallOptions(opts *rqliteInstallOptions) error {
	opts.scriptDir = resolveScriptDir(opts.scriptDir)
	opts.rqliteBinary = defaultPath(opts.rqliteBinary, filepath.FromSlash(defaultInstallWorkDir+"/bin/rqlite"))
	opts.rqlitedBinary = defaultPath(opts.rqlitedBinary, filepath.FromSlash(defaultInstallWorkDir+"/bin/rqlited"))
	opts.template = defaultPath(opts.template, filepath.Join(opts.scriptDir, "systemctl", "rqlite@.service.tmpl"))
	if err := validateInstallPath("work-dir", opts.workDir); err != nil {
		return err
	}
	if err := validateInstallPath("data-dir", opts.dataDir); err != nil {
		return err
	}
	if strings.TrimSpace(opts.runUser) == "" {
		opts.runUser = "root"
	}
	if strings.TrimSpace(opts.mode) == "" {
		opts.mode = rqliteModeInstall
	}
	opts.mode = strings.ToLower(strings.TrimSpace(opts.mode))
	if opts.mode != rqliteModeInstall && opts.mode != rqliteModeUpdate {
		return fmt.Errorf("rqlite mode must be %q or %q", rqliteModeInstall, rqliteModeUpdate)
	}
	if opts.runUser != "root" {
		return fmt.Errorf("rqlite service user must be root")
	}
	if err := validateServiceUser(opts.runUser); err != nil {
		return err
	}
	return validateSSHPort(opts.sshPort)
}

func parseRQLiteAddresses(value string) ([]rqliteNode, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return []rqliteNode{{ID: 1, Host: "127.0.0.1", HTTPAddress: "127.0.0.1:4001", RaftAddress: "127.0.0.1:4002"}}, nil
	}
	items := strings.Split(value, ",")
	nodes := make([]rqliteNode, 0, len(items))
	seenRaft := make(map[string]struct{}, len(items))
	for index, item := range items {
		parts := strings.Split(strings.TrimSpace(item), ";")
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid rqlite address %q: expected HTTP;Raft", item)
		}
		httpHost, httpPort, explicitHost, err := parseRQLiteEndpoint(parts[0], "127.0.0.1")
		if err != nil {
			return nil, fmt.Errorf("node %d HTTP address: %w", index+1, err)
		}
		raftHost, raftPort, _, err := parseRQLiteEndpoint(parts[1], httpHost)
		if err != nil {
			return nil, fmt.Errorf("node %d Raft address: %w", index+1, err)
		}
		raftAddress := net.JoinHostPort(raftHost, strconv.Itoa(raftPort))
		if _, exists := seenRaft[raftAddress]; exists {
			return nil, fmt.Errorf("duplicate rqlite Raft address %s", raftAddress)
		}
		seenRaft[raftAddress] = struct{}{}
		nodes = append(nodes, rqliteNode{
			ID: index + 1, Host: httpHost, ExplicitHost: explicitHost,
			HTTPAddress: net.JoinHostPort(httpHost, strconv.Itoa(httpPort)), RaftAddress: raftAddress,
		})
	}
	return nodes, nil
}

func parseRQLiteEndpoint(value, fallbackHost string) (string, int, bool, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", 0, false, fmt.Errorf("address is empty")
	}
	explicitHost := !strings.HasPrefix(value, ":")
	host, portText, err := net.SplitHostPort(value)
	if err != nil {
		return "", 0, false, fmt.Errorf("invalid host:port %q: %w", value, err)
	}
	if host == "" {
		host = fallbackHost
	}
	parsedIP := net.ParseIP(strings.Trim(host, "[]"))
	if parsedIP == nil {
		return "", 0, false, fmt.Errorf("host %q must be an IP address", host)
	}
	portNumber, err := strconv.Atoi(portText)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return "", 0, false, fmt.Errorf("port %q must be between 1 and 65535", portText)
	}
	return parsedIP.String(), portNumber, explicitHost, nil
}

func validateRQLiteClusterOptions(nodes []rqliteNode, opts rqliteInstallOptions) error {
	if len(nodes) <= 1 {
		if len(opts.sshUsers) > 0 || len(opts.sshPasswords) > 0 {
			return fmt.Errorf("ssh-user and ssh-password are only used for multi-node rqlite installation")
		}
		return nil
	}
	seenHosts := make(map[string]struct{}, len(nodes))
	for _, node := range nodes {
		if !node.ExplicitHost || net.ParseIP(node.Host).IsLoopback() {
			return fmt.Errorf("multi-node rqlite installation requires an explicit non-loopback IP for every node")
		}
		if _, exists := seenHosts[node.Host]; exists {
			return fmt.Errorf("multi-node rqlite installation requires a different IP for every node; duplicate %s", node.Host)
		}
		seenHosts[node.Host] = struct{}{}
	}
	if !validPerNodeValues(opts.sshUsers, len(nodes)) {
		return fmt.Errorf("ssh-user must be specified once for all nodes or once per node")
	}
	if !validPerNodeValues(opts.sshPasswords, len(nodes)) {
		return fmt.Errorf("ssh-password must be specified once for all nodes or once per node")
	}
	for _, value := range append(append([]string(nil), opts.sshUsers...), opts.sshPasswords...) {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("ssh-user and ssh-password cannot be empty")
		}
	}
	return nil
}

func validPerNodeValues(values []string, nodeCount int) bool {
	return len(values) == 1 || len(values) == nodeCount
}

func valueForNode(values []string, index int) string {
	if len(values) == 1 {
		return values[0]
	}
	return values[index]
}

func enableService(ctx context.Context, target installTarget, service string, noStart bool) error {
	if err := target.Run(ctx, "systemctl", "daemon-reload"); err != nil {
		return err
	}
	if err := target.Run(ctx, "systemctl", "enable", service); err != nil {
		return err
	}
	if noStart {
		return nil
	}
	return target.Run(ctx, "systemctl", "restart", service)
}

func renderUnitTemplate(filename string, data any) ([]byte, error) {
	tmpl, err := template.New(filepath.Base(filename)).Option("missingkey=error").ParseFiles(filename)
	if err != nil {
		return nil, fmt.Errorf("parse systemd template %s: %w", filename, err)
	}
	var output strings.Builder
	if err := tmpl.Execute(&output, data); err != nil {
		return nil, fmt.Errorf("render systemd template %s: %w", filename, err)
	}
	return []byte(output.String()), nil
}

func requireRegularFile(label, filename string) error {
	info, err := os.Stat(filename)
	if err != nil {
		return fmt.Errorf("stat %s %s: %w", label, filename, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s %s is not a regular file", label, filename)
	}
	return nil
}

func resolveScriptDir(value string) string {
	if strings.TrimSpace(value) != "" {
		return filepath.Clean(value)
	}
	executable, err := os.Executable()
	if err != nil {
		return "."
	}
	directory := filepath.Dir(executable)
	if strings.EqualFold(filepath.Base(directory), "bin") {
		return filepath.Dir(directory)
	}
	return directory
}

func defaultPath(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return filepath.Clean(value)
}

func validateInstallPath(name, value string) error {
	if !path.IsAbs(strings.ReplaceAll(value, "\\", "/")) {
		return fmt.Errorf("%s must be an absolute path", name)
	}
	if strings.ContainsAny(value, " \t\r\n\x00") {
		return fmt.Errorf("%s cannot contain whitespace or control characters", name)
	}
	return nil
}

var serviceUserPattern = regexp.MustCompile(`^[a-z_][a-z0-9_-]*[$]?$`)

func validateServiceUser(user string) error {
	if !serviceUserPattern.MatchString(user) {
		return fmt.Errorf("invalid service user %q", user)
	}
	return nil
}

func validateSSHPort(port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("ssh-port must be between 1 and 65535")
	}
	return nil
}

func targetDescription(host string) string {
	if strings.TrimSpace(host) == "" {
		return " locally"
	}
	return " on " + host
}

type localInstallTarget struct{ runner Runner }

func (t *localInstallTarget) InstallFile(ctx context.Context, source, destination string, mode os.FileMode) error {
	if samePath(source, destination) {
		return t.runner.Run(ctx, Command{Name: "chmod", Args: []string{fmt.Sprintf("%04o", mode.Perm()), destination}})
	}
	return t.runner.Run(ctx, Command{Name: "install", Args: []string{"-m", fmt.Sprintf("%04o", mode.Perm()), source, destination}})
}

func (t *localInstallTarget) InstallDir(_ context.Context, _, _ string) error {
	return fmt.Errorf("directory synchronization requires an SSH target")
}

func (t *localInstallTarget) InstallContent(ctx context.Context, content []byte, destination string, mode os.FileMode) error {
	temporary, err := os.CreateTemp("", "nmqctl-systemd-*")
	if err != nil {
		return err
	}
	name := temporary.Name()
	defer os.Remove(name)
	if _, err := temporary.Write(content); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return t.InstallFile(ctx, name, destination, mode)
}

func (t *localInstallTarget) Run(ctx context.Context, name string, args ...string) error {
	_, err := t.Output(ctx, name, args...)
	return err
}

func (t *localInstallTarget) Output(ctx context.Context, name string, args ...string) ([]byte, error) {
	output, err := t.runner.Output(ctx, Command{Name: name, Args: args})
	if err == nil {
		return output, nil
	}
	if detail := strings.TrimSpace(string(output)); detail != "" {
		return output, fmt.Errorf("%w: %s", err, detail)
	}
	return output, err
}

func (t *localInstallTarget) Close() error { return nil }

type remoteInstallTarget struct {
	remote  remoter.IRemoter
	out     io.Writer
	stage   string
	counter int
}

func newRemoteInstallTarget(opts sshInstallOptions, out io.Writer) (installTarget, error) {
	remote := remoter.NewRemoter(
		remoter.SetHost(opts.host), remoter.SetPort(opts.port), remoter.SetUser(opts.user), remoter.SetPassword(opts.password),
		remoter.SetPrivateKeyPath(opts.privateKey), remoter.SetPrivateKeyPassphrase(opts.privateKeyPassphrase),
		remoter.SetKnownHostsPath(opts.knownHosts), remoter.SetTrustUnknownHost(opts.trustUnknownHost), remoter.SetTimeout(20*time.Second),
	)
	if err := remote.Connect(); err != nil {
		return nil, err
	}
	stage := fmt.Sprintf("/tmp/nmqctl-install-%d", time.Now().UnixNano())
	if err := remote.CrateRemoteDir(stage); err != nil {
		_ = remote.Close()
		return nil, err
	}
	return &remoteInstallTarget{remote: remote, out: out, stage: stage}, nil
}

func (t *remoteInstallTarget) InstallFile(ctx context.Context, source, destination string, mode os.FileMode) error {
	t.counter++
	staged := path.Join(t.stage, fmt.Sprintf("%d-%s", t.counter, path.Base(destination)))
	if err := t.remote.UploadFile(source, staged); err != nil {
		return err
	}
	return t.Run(ctx, "install", "-m", fmt.Sprintf("%04o", mode.Perm()), staged, destination)
}

func (t *remoteInstallTarget) InstallDir(ctx context.Context, source, destination string) error {
	t.counter++
	staged := path.Join(t.stage, fmt.Sprintf("%d-%s", t.counter, path.Base(destination)))
	if err := t.remote.UploadDir(source, staged); err != nil {
		return fmt.Errorf("stage directory %s at %s: %w", source, staged, err)
	}
	if err := t.Run(ctx, "rm", "-rf", "--", destination); err != nil {
		return err
	}
	if err := t.Run(ctx, "mv", "--", staged, destination); err != nil {
		return err
	}
	return nil
}

func (t *remoteInstallTarget) InstallContent(ctx context.Context, content []byte, destination string, mode os.FileMode) error {
	t.counter++
	staged := path.Join(t.stage, fmt.Sprintf("%d-%s", t.counter, path.Base(destination)))
	if err := t.remote.WriteFile(staged, content, 0o600); err != nil {
		return err
	}
	return t.Run(ctx, "install", "-m", fmt.Sprintf("%04o", mode.Perm()), staged, destination)
}

func (t *remoteInstallTarget) Run(ctx context.Context, name string, args ...string) error {
	_, err := t.Output(ctx, name, args...)
	return err
}

func (t *remoteInstallTarget) Output(ctx context.Context, name string, args ...string) ([]byte, error) {
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, shellQuote(name))
	for _, arg := range args {
		parts = append(parts, shellQuote(arg))
	}
	command := strings.Join(parts, " ")
	_, _ = fmt.Fprintf(t.out, "$ ssh %s\n", command)
	output, err := t.remote.RunCmdContext(ctx, command)
	if len(output) > 0 {
		_, _ = t.out.Write(output)
	}
	if err != nil {
		if detail := strings.TrimSpace(string(output)); detail != "" {
			return output, fmt.Errorf("run remote command: %w: %s", err, detail)
		}
		return output, fmt.Errorf("run remote command: %w", err)
	}
	return output, nil
}

func (t *remoteInstallTarget) Close() error {
	var result error
	if t.stage != "" {
		if err := t.remote.DeleteDir(t.stage); err != nil {
			result = errors.Join(result, err)
		}
	}
	return errors.Join(result, t.remote.Close())
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func samePath(left, right string) bool {
	leftPath, leftErr := filepath.Abs(left)
	rightPath, rightErr := filepath.Abs(right)
	if leftErr != nil || rightErr != nil {
		return filepath.Clean(left) == filepath.Clean(right)
	}
	return leftPath == rightPath
}
