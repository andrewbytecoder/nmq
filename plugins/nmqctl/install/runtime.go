package install

import (
	"context"
	"io"

	"github.com/andrewbytecoder/nmq/plugins/nmqctl/internal/common"
)

type RuntimeSSH struct {
	Host, User, Password, PrivateKey, PrivateKeyPassphrase, KnownHosts string
	Port                                                               int
	TrustUnknownHost                                                   bool
}

type RuntimeRQLiteNode struct {
	ID                                    int
	HTTPAddress, RaftAddress, JoinAddress string
	SSH                                   RuntimeSSH
}

type RuntimeRQLitePlan struct {
	ScriptDir, WorkDir, DataDir, RunUser, Mode string
	Nodes                                      []RuntimeRQLiteNode
}

type RuntimeNMQRequest struct {
	ScriptDir, WorkDir, RemoteDir, RunUser, Config                       string
	NMQBinary, NMQCTLBinary, RQLiteBinary, RQLitedBinary, RQLiteTemplate string
	SSH                                                                  RuntimeSSH
}

type RuntimeGUIRequest struct {
	NginxDir, UnitFile string
	Targets            []RuntimeSSH
}

func NewRuntimeInstaller(out io.Writer) *Installer {
	if out == nil {
		out = io.Discard
	}
	return &Installer{out: out, runner: common.NewExecRunner(out), remoteFactory: newRemoteInstallTarget}
}

func (i *Installer) InstallRuntimeRQLite(ctx context.Context, plan RuntimeRQLitePlan) error {
	opts := rqliteInstallOptions{
		scriptDir: plan.ScriptDir, workDir: plan.WorkDir, dataDir: plan.DataDir, runUser: plan.RunUser, mode: plan.Mode,
		sshPort: defaultSSHPort, trustUnknownHost: true,
	}
	if err := normalizeRQLiteInstallOptions(&opts); err != nil {
		return err
	}
	for label, source := range map[string]string{"rqlite binary": opts.rqliteBinary, "rqlited binary": opts.rqlitedBinary, "rqlite systemd template": opts.template} {
		if err := requireRegularFile(label, source); err != nil {
			return err
		}
	}
	for _, item := range plan.Nodes {
		node := rqliteNode{ID: item.ID, HTTPAddress: item.HTTPAddress, RaftAddress: item.RaftAddress, JoinAddress: item.JoinAddress}
		if err := i.installRQLiteNode(ctx, opts, node, runtimeSSHOptions(item.SSH)); err != nil {
			return err
		}
	}
	return nil
}

func (i *Installer) InstallRuntimeNMQ(ctx context.Context, request RuntimeNMQRequest) error {
	return i.InstallNMQ(ctx, nmqInstallOptions{
		scriptDir: request.ScriptDir, workDir: request.WorkDir, remoteDir: request.RemoteDir,
		runUser: request.RunUser, config: request.Config, binary: request.NMQBinary,
		nmqctlBinary: request.NMQCTLBinary, rqliteBinary: request.RQLiteBinary,
		rqlitedBinary: request.RQLitedBinary, rqliteTemplate: request.RQLiteTemplate,
		ssh: runtimeSSHOptions(request.SSH),
	})
}

func (i *Installer) InstallRuntimeGUI(ctx context.Context, request RuntimeGUIRequest) error {
	opts := guiInstallOptions{nginxDir: request.NginxDir, unitFile: request.UnitFile, sshPort: defaultSSHPort, trustUnknownHost: true}
	for _, target := range request.Targets {
		opts.sshHosts = append(opts.sshHosts, target.Host)
		opts.sshUsers = append(opts.sshUsers, target.User)
		opts.sshPasswords = append(opts.sshPasswords, target.Password)
		if target.Port > 0 {
			opts.sshPort = target.Port
		}
	}
	return i.InstallGUI(ctx, opts)
}

func runtimeSSHOptions(value RuntimeSSH) sshInstallOptions {
	port := value.Port
	if port == 0 {
		port = defaultSSHPort
	}
	return sshInstallOptions{
		host: value.Host, port: port, user: value.User, password: value.Password,
		privateKey: value.PrivateKey, privateKeyPassphrase: value.PrivateKeyPassphrase,
		knownHosts: value.KnownHosts, trustUnknownHost: value.TrustUnknownHost,
	}
}
