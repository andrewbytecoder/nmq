package install

import (
	"context"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/spf13/cobra"
)

const (
	defaultGUINginxDir = "/home/gui/nginx"
	defaultGUIUnitFile = "/usr/lib/systemd/system/nginx.service"
)

type guiInstallOptions struct {
	nginxDir         string
	unitFile         string
	sshHosts         []string
	sshPort          int
	sshUsers         []string
	sshPasswords     []string
	knownHosts       string
	trustUnknownHost bool
}

func newInstallGUICommand(deps commandDependencies) *cobra.Command {
	opts := &guiInstallOptions{}
	cmd := &cobra.Command{
		Use:   "gui",
		Short: "Synchronize an installed GUI to SSH hosts and start nginx",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return newInstaller(cmd, deps).InstallGUI(cmd.Context(), *opts)
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&opts.nginxDir, "nginx-dir", defaultGUINginxDir, "local GUI nginx directory and remote destination")
	flags.StringVar(&opts.unitFile, "unit-file", defaultGUIUnitFile, "local nginx systemd unit and remote destination")
	flags.StringArrayVar(&opts.sshHosts, "ssh-host", nil, "target SSH host; repeat for multiple machines")
	flags.IntVar(&opts.sshPort, "ssh-port", defaultSSHPort, "SSH port used for every target")
	flags.StringArrayVar(&opts.sshUsers, "ssh-user", nil, "SSH user; repeat per target or specify once for all targets")
	flags.StringArrayVar(&opts.sshPasswords, "ssh-password", nil, "SSH password; repeat per target or specify once for all targets")
	flags.StringVar(&opts.knownHosts, "known-hosts", "", "SSH known_hosts file")
	flags.BoolVar(&opts.trustUnknownHost, "trust-unknown-host", true, "trust and persist an SSH host key on first connection")
	return cmd
}

func (i *Installer) InstallGUI(ctx context.Context, opts guiInstallOptions) error {
	if err := validateGUIInstallOptions(opts); err != nil {
		return err
	}
	if err := requireDirectory("GUI nginx directory", opts.nginxDir); err != nil {
		return err
	}
	if err := requireRegularFile("nginx systemd unit", opts.unitFile); err != nil {
		return err
	}
	unitContent, err := os.ReadFile(opts.unitFile)
	if err != nil {
		return fmt.Errorf("read nginx systemd unit %s: %w", opts.unitFile, err)
	}

	for index, host := range opts.sshHosts {
		ssh := sshInstallOptions{
			host: strings.TrimSpace(host), port: opts.sshPort,
			user: valueForNode(opts.sshUsers, index), password: valueForNode(opts.sshPasswords, index),
			knownHosts: opts.knownHosts, trustUnknownHost: opts.trustUnknownHost,
		}
		if err := i.installGUIHost(ctx, opts, unitContent, ssh); err != nil {
			return fmt.Errorf("install GUI on %s: %w", host, err)
		}
	}
	return nil
}

func (i *Installer) installGUIHost(ctx context.Context, opts guiInstallOptions, unitContent []byte, ssh sshInstallOptions) error {
	target, err := i.remoteFactory(ssh, i.out)
	if err != nil {
		return err
	}
	defer target.Close()

	stopCommand := "if systemctl cat nginx.service >/dev/null 2>&1; then systemctl stop nginx.service; fi"
	if err := target.Run(ctx, "/bin/sh", "-c", stopCommand); err != nil {
		return err
	}
	if err := target.Run(ctx, "install", "-d", path.Dir(opts.nginxDir)); err != nil {
		return err
	}
	if err := target.InstallDir(ctx, opts.nginxDir, opts.nginxDir); err != nil {
		return err
	}
	if err := target.Run(ctx, "rm", "-f", "--", opts.unitFile); err != nil {
		return err
	}
	if err := target.InstallContent(ctx, unitContent, opts.unitFile, 0o644); err != nil {
		return err
	}
	if err := target.Run(ctx, "systemctl", "daemon-reload"); err != nil {
		return err
	}
	if err := target.Run(ctx, "systemctl", "start", "nginx.service"); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(i.out, "GUI synchronized to %s and nginx.service started\n", ssh.host)
	return nil
}

func validateGUIInstallOptions(opts guiInstallOptions) error {
	if err := validateInstallPath("nginx-dir", opts.nginxDir); err != nil {
		return err
	}
	cleanedNginxDir := path.Clean(opts.nginxDir)
	components := strings.FieldsFunc(cleanedNginxDir, func(r rune) bool { return r == '/' })
	if len(components) < 3 {
		return fmt.Errorf("refuse unsafe nginx-dir %q: use a dedicated directory such as /home/gui/nginx", opts.nginxDir)
	}
	if err := validateInstallPath("unit-file", opts.unitFile); err != nil {
		return err
	}
	if err := validateSSHPort(opts.sshPort); err != nil {
		return err
	}
	if len(opts.sshHosts) == 0 {
		return fmt.Errorf("at least one ssh-host is required")
	}
	if !validPerNodeValues(opts.sshUsers, len(opts.sshHosts)) {
		return fmt.Errorf("ssh-user must be specified once for all targets or once per target")
	}
	if !validPerNodeValues(opts.sshPasswords, len(opts.sshHosts)) {
		return fmt.Errorf("ssh-password must be specified once for all targets or once per target")
	}
	seen := make(map[string]struct{}, len(opts.sshHosts))
	for _, host := range opts.sshHosts {
		host = strings.TrimSpace(host)
		if host == "" {
			return fmt.Errorf("ssh-host cannot be empty")
		}
		if _, exists := seen[host]; exists {
			return fmt.Errorf("ssh-host %s was specified more than once", host)
		}
		seen[host] = struct{}{}
	}
	for _, value := range append(append([]string(nil), opts.sshUsers...), opts.sshPasswords...) {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("ssh-user and ssh-password cannot be empty")
		}
	}
	return nil
}

func requireDirectory(label, directory string) error {
	info, err := os.Stat(directory)
	if err != nil {
		return fmt.Errorf("stat %s %s: %w", label, directory, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s %s is not a directory", label, directory)
	}
	return nil
}
