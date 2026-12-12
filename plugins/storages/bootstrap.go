package storages

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	dpcore "github.com/andrewbytecoder/nmq/interfaces/dpcore"
	"github.com/andrewbytecoder/nmq/internal/config"
	"github.com/andrewbytecoder/nmq/pkg/files"
	"github.com/andrewbytecoder/nmq/pkg/network"
	"github.com/andrewbytecoder/nmq/pkg/remoter"
	"github.com/andrewbytecoder/nmq/plugins/nmqctl/install"
	repository "github.com/andrewbytecoder/nmq/plugins/storages/repository"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

var bootstrapMu sync.Mutex

type clusterSSHRemote interface {
	RunCmdContext(context.Context, string) ([]byte, error)
	Close() error
}

var newClusterSSHRemote = func(node dpcore.StorageBootstrapNode) (clusterSSHRemote, error) {
	remote := remoter.NewRemoter(
		remoter.SetHost(node.InternalIP), remoter.SetPort(effectiveSSHPort(node)),
		remoter.SetUser(node.User), remoter.SetPassword(node.Password),
		remoter.SetTrustUnknownHost(true), remoter.SetTimeout(20*time.Second),
	)
	if err := remote.Connect(); err != nil {
		return nil, err
	}
	return remote, nil
}

type clusterSSHNode struct {
	node   dpcore.StorageBootstrapNode
	remote clusterSSHRemote
}

const ensureSSHKeyCommand = `umask 077; install -d -m 0700 "$HOME/.ssh"; for name in id_ed25519 id_ecdsa id_rsa; do if [ -s "$HOME/.ssh/$name" ]; then if [ ! -s "$HOME/.ssh/$name.pub" ]; then ssh-keygen -y -f "$HOME/.ssh/$name" > "$HOME/.ssh/$name.pub"; chmod 0600 "$HOME/.ssh/$name.pub"; fi; cat "$HOME/.ssh/$name.pub"; exit 0; fi; done; ssh-keygen -q -m PEM -t rsa -b 3072 -N '' -f "$HOME/.ssh/id_rsa"; cat "$HOME/.ssh/id_rsa.pub"`

type bootstrapLogWriter struct {
	log     *zap.Logger
	mu      sync.Mutex
	pending string
}

// prepareClusterSSH implements Java ssh_config.sh's intent before rqlite is
// installed. It preserves existing keys and makes every ConfigEnv host trust
// every other host's login key.
func prepareClusterSSH(ctx context.Context, nodes []dpcore.StorageBootstrapNode, log *zap.Logger) error {
	if len(nodes) < 2 {
		return nil
	}
	hasCredentials := false
	for _, node := range nodes {
		if strings.TrimSpace(node.User) != "" || node.Password != "" {
			hasCredentials = true
			break
		}
	}
	// plat_config describes an already provisioned environment and does not
	// carry SSH credentials. Preserve that flow; frontend ConfigEnv supplies
	// credentials and therefore enables passwordless setup.
	if !hasCredentials {
		if log != nil {
			log.Info("skip cluster passwordless SSH setup because ConfigEnv has no credentials")
		}
		return nil
	}
	unique, err := uniqueClusterSSHNodes(nodes)
	if err != nil {
		return err
	}
	if len(unique) < 2 {
		return nil
	}
	if log == nil {
		log = zap.NewNop()
	}

	connected := make([]clusterSSHNode, 0, len(unique))
	defer func() {
		for index := range connected {
			if err := connected[index].remote.Close(); err != nil {
				log.Warn("close cluster SSH connection failed", zap.String("host", connected[index].node.InternalIP), zap.Error(err))
			}
		}
	}()
	for _, node := range unique {
		remote, err := newClusterSSHRemote(node)
		if err != nil {
			return fmt.Errorf("connect %s@%s:%d with ConfigEnv credentials: %w", node.User, node.InternalIP, effectiveSSHPort(node), err)
		}
		connected = append(connected, clusterSSHNode{node: node, remote: remote})
	}

	publicKeys := make([]string, 0, len(connected))
	for index := range connected {
		output, err := connected[index].remote.RunCmdContext(ctx, ensureSSHKeyCommand)
		if err != nil {
			return fmt.Errorf("generate or read SSH key on %s: %w", connected[index].node.InternalIP, err)
		}
		key := strings.TrimSpace(string(output))
		if !validPublicKeyLine(key) {
			return fmt.Errorf("generate or read SSH key on %s: invalid public key output", connected[index].node.InternalIP)
		}
		publicKeys = append(publicKeys, key)
	}

	payload := base64.StdEncoding.EncodeToString([]byte(strings.Join(publicKeys, "\n") + "\n"))
	for index := range connected {
		if _, err := connected[index].remote.RunCmdContext(ctx, authorizeClusterKeysCommand(payload)); err != nil {
			return fmt.Errorf("authorize cluster SSH keys on %s: %w", connected[index].node.InternalIP, err)
		}
		if _, err := connected[index].remote.RunCmdContext(ctx, knownHostsCommand(unique)); err != nil {
			return fmt.Errorf("populate known_hosts on %s: %w", connected[index].node.InternalIP, err)
		}
	}

	if err := verifyClusterPasswordlessSSH(ctx, connected, unique); err != nil {
		return err
	}
	log.Info("cluster passwordless SSH configured", zap.Int("nodes", len(connected)))
	return nil
}

func (w *bootstrapLogWriter) Write(content []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	text := w.pending + string(content)
	lines := strings.Split(text, "\n")
	w.pending = lines[len(lines)-1]
	for _, line := range lines[:len(lines)-1] {
		if line = strings.TrimSpace(line); line != "" {
			w.log.Info("rqlite bootstrap", zap.String("step", line))
		}
	}
	return len(content), nil
}

type plannedInstance struct {
	ID       int
	Node     dpcore.StorageBootstrapNode
	HTTPPort int
	RaftPort int
}

func (c *Component) Bootstrap(ctx context.Context, request dpcore.StorageBootstrapRequest) error {
	bootstrapMu.Lock()
	defer bootstrapMu.Unlock()
	if c.storage.Ready() {
		return c.storage.AutoMigrate()
	}
	database := *config.GetDatabase()
	if strings.TrimSpace(database.DataDir) == "" {
		database.DataDir = filepath.Join(request.WorkDir, "data")
	}
	if !strings.EqualFold(database.Type, dpcore.StorageRQLite) {
		return c.initializeStorage(ctx, database)
	}
	if !config.CanInstallHostServices() {
		if len(database.Addresses) == 0 {
			return fmt.Errorf("runtime_env %s cannot install rqlite; database.addresses is required", request.RuntimeEnv)
		}
		return c.initializeStorage(ctx, database)
	}
	localIP := configuredLocalIP()
	nodes, err := prioritizeLocalMaster(request.Nodes, localIP)
	if err != nil {
		return err
	}
	localIP = nodes[0].InternalIP
	if err := prepareClusterSSH(ctx, nodes, c.Log); err != nil {
		return fmt.Errorf("prepare cluster passwordless SSH: %w", err)
	}
	instances, err := planRQLiteInstances(nodes, database.Port, database.RaftPort)
	if err != nil {
		return err
	}
	if err := prioritizePlannedLeader(instances, nodes[0], localIP); err != nil {
		return err
	}
	c.Log.Info("start rqlite cluster bootstrap", zap.String("localIP", localIP), zap.Int("instances", len(instances)))
	installer := install.NewRuntimeInstaller(&bootstrapLogWriter{log: c.Log})
	plan := install.RuntimeRQLitePlan{
		ScriptDir: request.WorkDir, WorkDir: request.WorkDir, DataDir: database.DataDir,
		RunUser: "root", Mode: "install",
	}
	join := net.JoinHostPort(instances[0].Node.InternalIP, strconv.Itoa(instances[0].RaftPort))
	for _, instance := range instances {
		ssh := install.RuntimeSSH{}
		if instance.Node.InternalIP != localIP {
			ssh = install.RuntimeSSH{Host: instance.Node.InternalIP, Port: instance.Node.SSHPort, User: instance.Node.User, Password: instance.Node.Password, TrustUnknownHost: true}
		}
		joinAddress := ""
		if instance.ID > 1 {
			joinAddress = join
		}
		plan.Nodes = append(plan.Nodes, install.RuntimeRQLiteNode{
			ID: instance.ID, HTTPAddress: net.JoinHostPort(instance.Node.InternalIP, strconv.Itoa(instance.HTTPPort)),
			RaftAddress: net.JoinHostPort(instance.Node.InternalIP, strconv.Itoa(instance.RaftPort)), JoinAddress: joinAddress, SSH: ssh,
		})
		c.Log.Info("planned rqlite node",
			zap.Int("nodeID", instance.ID), zap.String("host", instance.Node.InternalIP),
			zap.Int("httpPort", instance.HTTPPort), zap.Int("raftPort", instance.RaftPort),
			zap.String("join", joinAddress), zap.Bool("local", ssh.Host == ""))
	}
	if len(plan.Nodes) > 0 {
		c.Log.Info("install rqlite nodes", zap.Int("count", len(plan.Nodes)))
		if err := installer.InstallRuntimeRQLite(ctx, plan); err != nil {
			return fmt.Errorf("install rqlite cluster: %w", err)
		}
		c.Log.Info("rqlite node installation commands completed")
	}
	database.Addresses = make([]string, 0, len(instances))
	for _, instance := range instances {
		database.Addresses = append(database.Addresses, "http://"+net.JoinHostPort(instance.Node.InternalIP, strconv.Itoa(instance.HTTPPort)))
	}
	database.Host = instances[0].Node.InternalIP
	database.Port = instances[0].HTTPPort
	database.RaftPort = instances[0].RaftPort
	if err := waitRQLite(ctx, database, c.Log); err != nil {
		return err
	}
	c.Log.Info("rqlite cluster is ready", zap.Strings("addresses", database.Addresses))
	if err := updateDatabaseConfig(resolveConfigPath(request.WorkDir), database); err != nil {
		return err
	}
	c.Log.Info("persisted rqlite database configuration", zap.String("config", resolveConfigPath(request.WorkDir)))
	*config.GetDatabase() = database
	if err := c.initializeStorage(ctx, database); err != nil {
		return fmt.Errorf("initialize and migrate rqlite storage: %w", err)
	}
	if err := c.storage.PersistRQLiteMetadata(database.Addresses); err != nil {
		return fmt.Errorf("persist rqlite node metadata: %w", err)
	}
	c.Log.Info("rqlite storage initialized and migrated")
	return nil
}

func (c *Component) InstallPeers(ctx context.Context, request dpcore.StorageBootstrapRequest) error {
	bootstrapMu.Lock()
	defer bootstrapMu.Unlock()
	if c.peersInstalled {
		return nil
	}
	localIP := configuredLocalIP()
	nodes, err := prioritizeLocalMaster(request.Nodes, localIP)
	if err != nil {
		return err
	}
	localIP = nodes[0].InternalIP
	installer := install.NewRuntimeInstaller(&bootstrapLogWriter{log: c.Log})
	configPath := resolveConfigPath(request.WorkDir)
	var guiTargets []install.RuntimeSSH
	for _, node := range request.Nodes {
		if !strings.EqualFold(node.Type, "MASTER") || node.InternalIP == localIP {
			continue
		}
		ssh := install.RuntimeSSH{Host: node.InternalIP, Port: node.SSHPort, User: node.User, Password: node.Password, TrustUnknownHost: true}
		peerConfig, err := os.CreateTemp(filepath.Dir(configPath), "ncp-peer-*.yaml")
		if err != nil {
			return fmt.Errorf("create temporary NCP config for %s: %w", node.InternalIP, err)
		}
		peerConfigPath := peerConfig.Name()
		if err := peerConfig.Close(); err != nil {
			_ = os.Remove(peerConfigPath)
			return fmt.Errorf("close temporary NCP config for %s: %w", node.InternalIP, err)
		}
		if err := config.WriteRuntimeAddressConfig(configPath, peerConfigPath, node.InternalIP); err != nil {
			_ = os.Remove(peerConfigPath)
			return fmt.Errorf("render NCP config for %s: %w", node.InternalIP, err)
		}
		if err := installer.InstallRuntimeNMQ(ctx, install.RuntimeNMQRequest{
			ScriptDir: request.WorkDir, WorkDir: request.WorkDir, RemoteDir: request.WorkDir + "/", RunUser: "root", Config: peerConfigPath, SSH: ssh,
		}); err != nil {
			_ = os.Remove(peerConfigPath)
			return fmt.Errorf("install NCP on %s: %w", node.InternalIP, err)
		}
		_ = os.Remove(peerConfigPath)
		guiTargets = append(guiTargets, ssh)
	}
	if len(guiTargets) > 0 {
		if err := installer.InstallRuntimeGUI(ctx, install.RuntimeGUIRequest{NginxDir: "/home/gui/nginx", UnitFile: "/usr/lib/systemd/system/nginx.service", Targets: guiTargets}); err != nil {
			return err
		}
	}
	c.peersInstalled = true
	return nil
}

func resolveConfigPath(workDir string) string {
	installed := filepath.Join(workDir, "config", "ncp.yaml")
	if _, err := os.Stat(installed); err == nil {
		return installed
	}
	return filepath.Join(workDir, "ncp.yaml")
}

func (c *Component) initializeStorage(ctx context.Context, cfg config.DatabaseConfig) error {
	if err := c.storage.Initialize(ctx, storageOptions(c.NmqCtx.GetWorkDir(), cfg)); err != nil {
		return err
	}
	return c.storage.AutoMigrate()
}

func planRQLiteInstances(nodes []dpcore.StorageBootstrapNode, httpPort, raftPort int) ([]plannedInstance, error) {
	if httpPort == 0 {
		httpPort = 4001
	}
	if raftPort == 0 {
		raftPort = httpPort + 1
	}
	masters, workers := splitAndSortNodes(nodes)
	if len(masters) == 0 {
		return nil, fmt.Errorf("at least one MASTER is required for rqlite")
	}
	selected := append([]dpcore.StorageBootstrapNode(nil), masters...)
	if len(selected) > 3 {
		selected = selected[:3]
	}
	for len(selected) < 3 && len(workers) > 0 {
		selected = append(selected, workers[0])
		workers = workers[1:]
	}
	if len(masters) == 1 && len(selected) == 2 {
		selected = append(selected, selected[1])
	}
	instances := make([]plannedInstance, len(selected))
	perHost := map[string]int{}
	for index, node := range selected {
		offset := perHost[node.InternalIP] * 2
		perHost[node.InternalIP]++
		instances[index] = plannedInstance{ID: index + 1, Node: node, HTTPPort: httpPort + offset, RaftPort: raftPort + offset}
	}
	return instances, nil
}

func prioritizePlannedLeader(instances []plannedInstance, localNode dpcore.StorageBootstrapNode, localIP string) error {
	index := -1
	for i := range instances {
		if instances[i].Node.InternalIP == localIP {
			index = i
			break
		}
	}
	if index < 0 && len(instances) > 0 {
		instances[len(instances)-1] = plannedInstance{Node: localNode, HTTPPort: instances[0].HTTPPort, RaftPort: instances[0].RaftPort}
		index = len(instances) - 1
	}
	if index < 0 {
		return fmt.Errorf("local MASTER %s was not selected for rqlite", localIP)
	}
	if index > 0 {
		instances[0], instances[index] = instances[index], instances[0]
	}
	for i := range instances {
		instances[i].ID = i + 1
	}
	return nil
}

func splitAndSortNodes(nodes []dpcore.StorageBootstrapNode) (masters, workers []dpcore.StorageBootstrapNode) {
	for _, node := range nodes {
		if strings.EqualFold(node.Type, "MASTER") {
			masters = append(masters, node)
		} else {
			workers = append(workers, node)
		}
	}
	less := func(items []dpcore.StorageBootstrapNode) {
		sort.Slice(items, func(i, j int) bool { return compareIP(items[i].InternalIP, items[j].InternalIP) < 0 })
	}
	less(masters)
	less(workers)
	return
}

func uniqueClusterSSHNodes(nodes []dpcore.StorageBootstrapNode) ([]dpcore.StorageBootstrapNode, error) {
	byHost := make(map[string]dpcore.StorageBootstrapNode, len(nodes))
	for _, node := range nodes {
		node.InternalIP = strings.TrimSpace(node.InternalIP)
		node.User = strings.TrimSpace(node.User)
		if node.InternalIP == "" {
			return nil, errors.New("cluster SSH node has no internal IP")
		}
		if node.User == "" {
			return nil, fmt.Errorf("cluster SSH node %s has no user", node.InternalIP)
		}
		if node.Password == "" {
			return nil, fmt.Errorf("cluster SSH node %s has no password for initial setup", node.InternalIP)
		}
		if previous, exists := byHost[node.InternalIP]; exists {
			if previous.User != node.User || previous.Password != node.Password || effectiveSSHPort(previous) != effectiveSSHPort(node) {
				return nil, fmt.Errorf("cluster SSH node %s has conflicting credentials", node.InternalIP)
			}
			continue
		}
		byHost[node.InternalIP] = node
	}
	result := make([]dpcore.StorageBootstrapNode, 0, len(byHost))
	for _, node := range byHost {
		result = append(result, node)
	}
	sort.Slice(result, func(i, j int) bool { return compareIP(result[i].InternalIP, result[j].InternalIP) < 0 })
	return result, nil
}

func effectiveSSHPort(node dpcore.StorageBootstrapNode) int {
	if node.SSHPort > 0 {
		return node.SSHPort
	}
	return 22
}

func validPublicKeyLine(value string) bool {
	fields := strings.Fields(value)
	if len(fields) < 2 {
		return false
	}
	keyType := fields[0]
	return strings.HasPrefix(keyType, "ssh-") || strings.HasPrefix(keyType, "ecdsa-") ||
		strings.HasPrefix(keyType, "sk-ssh-") || strings.HasPrefix(keyType, "sk-ecdsa-")
}

func authorizeClusterKeysCommand(encodedKeys string) string {
	return `umask 077; install -d -m 0700 "$HOME/.ssh"; touch "$HOME/.ssh/authorized_keys"; chmod 0600 "$HOME/.ssh/authorized_keys"; ` +
		`tmp=$(mktemp "$HOME/.ssh/ncp-cluster-keys.XXXXXX"); trap 'rm -f "$tmp"' EXIT; ` +
		`printf '%s' ` + shellQuoteSSH(encodedKeys) + ` | base64 -d > "$tmp"; ` +
		`while IFS= read -r key; do [ -z "$key" ] || grep -qxF "$key" "$HOME/.ssh/authorized_keys" || printf '%s\n' "$key" >> "$HOME/.ssh/authorized_keys"; done < "$tmp"`
}

func knownHostsCommand(nodes []dpcore.StorageBootstrapNode) string {
	parts := []string{`umask 077`, `install -d -m 0700 "$HOME/.ssh"`, `touch "$HOME/.ssh/known_hosts"`, `chmod 0600 "$HOME/.ssh/known_hosts"`}
	for _, node := range nodes {
		host := shellQuoteSSH(node.InternalIP)
		port := strconv.Itoa(effectiveSSHPort(node))
		portHost := shellQuoteSSH("[" + node.InternalIP + "]:" + port)
		parts = append(parts,
			`ssh-keygen -R `+host+` -f "$HOME/.ssh/known_hosts" >/dev/null 2>&1 || true`,
			`ssh-keygen -R `+portHost+` -f "$HOME/.ssh/known_hosts" >/dev/null 2>&1 || true`,
			`ssh-keyscan -T 10 -p `+port+` `+host+` >> "$HOME/.ssh/known_hosts" 2>/dev/null || exit 1`)
	}
	return strings.Join(parts, "; ")
}

func verifyClusterPasswordlessSSH(ctx context.Context, sources []clusterSSHNode, targets []dpcore.StorageBootstrapNode) error {
	for sourceIndex := range sources {
		for _, target := range targets {
			if target.InternalIP == sources[sourceIndex].node.InternalIP {
				continue
			}
			if _, err := sources[sourceIndex].remote.RunCmdContext(ctx, verifyPasswordlessCommand(target)); err != nil {
				return fmt.Errorf("verify passwordless SSH %s -> %s@%s:%d: %w", sources[sourceIndex].node.InternalIP,
					target.User, target.InternalIP, effectiveSSHPort(target), err)
			}
		}
	}
	return nil
}

func verifyPasswordlessCommand(target dpcore.StorageBootstrapNode) string {
	return `ssh -o BatchMode=yes -o PasswordAuthentication=no -o KbdInteractiveAuthentication=no ` +
		`-o StrictHostKeyChecking=yes -o ConnectTimeout=10 -p ` + strconv.Itoa(effectiveSSHPort(target)) + ` ` +
		shellQuoteSSH(target.User+"@"+target.InternalIP) + ` true`
}

func shellQuoteSSH(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func prioritizeLocalMaster(nodes []dpcore.StorageBootstrapNode, localIP string) ([]dpcore.StorageBootstrapNode, error) {
	result := append([]dpcore.StorageBootstrapNode(nil), nodes...)
	index := -1
	for i, node := range result {
		if storageNodeMatchesIP(node, localIP) && strings.EqualFold(node.Type, "MASTER") {
			index = i
			break
		}
	}
	if index < 0 {
		return nil, fmt.Errorf("local NCP host %s is not a MASTER in ConfigEnv", localIP)
	}
	local := result[index]
	result = append(result[:index], result[index+1:]...)
	masters, workers := splitAndSortNodes(result)
	return append([]dpcore.StorageBootstrapNode{local}, append(masters, workers...)...), nil
}

func storageNodeMatchesIP(node dpcore.StorageBootstrapNode, address string) bool {
	wanted := network.NormalizeIP(address)
	if wanted == "" {
		return false
	}
	for _, candidate := range []string{node.InternalIP, node.InternalIPv6, node.ExternalIP, node.ExternalIPv6} {
		if network.NormalizeIP(candidate) == wanted {
			return true
		}
	}
	return false
}

func compareIP(left, right string) int {
	a, b := net.ParseIP(left), net.ParseIP(right)
	if a == nil || b == nil {
		return strings.Compare(left, right)
	}
	return strings.Compare(a.To16().String(), b.To16().String())
}

func configuredLocalIP() string {
	value := strings.TrimSpace(config.GetAddress())
	if value == "" {
		value = strings.TrimSpace(config.GetConfig().DP.Address)
	}
	return strings.Trim(value, "[]")
}

func waitRQLite(ctx context.Context, cfg config.DatabaseConfig, log *zap.Logger) error {
	if log == nil {
		log = zap.NewNop()
	}
	deadline := time.NewTimer(2 * time.Minute)
	defer deadline.Stop()
	attempt := 0
	var lastErr error
	for {
		attempt++
		test := repository.NewDeferredStorage(nil)
		err := test.Initialize(ctx, storageOptions("", cfg))
		_ = test.Close()
		if err == nil {
			return nil
		}
		lastErr = err
		log.Info("wait for rqlite cluster", zap.Int("attempt", attempt), zap.Error(err))
		select {
		case <-ctx.Done():
			return rqliteWaitError(ctx.Err(), lastErr)
		case <-deadline.C:
			return rqliteWaitError(fmt.Errorf("readiness timeout after 2m"), lastErr)
		case <-time.After(2 * time.Second):
		}
	}
}

func rqliteWaitError(reason, lastErr error) error {
	diagnostics := localRQLiteDiagnostics()
	if diagnostics == "" {
		return fmt.Errorf("wait for rqlite cluster: %w; last connection error: %v", reason, lastErr)
	}
	return fmt.Errorf("wait for rqlite cluster: %w; last connection error: %v; local diagnostics: %s", reason, lastErr, diagnostics)
}

func localRQLiteDiagnostics() string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "/bin/sh", "-c",
		"systemctl status --no-pager -l rqlite@1.service 2>&1; journalctl -u rqlite@1.service -n 80 --no-pager 2>&1")
	output, _ := command.CombinedOutput()
	text := strings.TrimSpace(string(output))
	const maxDiagnosticBytes = 16 * 1024
	if len(text) > maxDiagnosticBytes {
		text = text[len(text)-maxDiagnosticBytes:]
	}
	return text
}

func updateDatabaseConfig(configPath string, database config.DatabaseConfig) error {
	content, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("read NCP config: %w", err)
	}
	var root map[string]any
	if err := yaml.Unmarshal(content, &root); err != nil {
		return fmt.Errorf("parse NCP config: %w", err)
	}
	encoded, err := files.MarshalYAML(database)
	if err != nil {
		return err
	}
	var db map[string]any
	if err := yaml.Unmarshal(encoded, &db); err != nil {
		return err
	}
	root["database"] = db
	updated, err := files.MarshalYAML(root)
	if err != nil {
		return err
	}
	temporary := configPath + ".tmp"
	if err := os.WriteFile(temporary, updated, 0o600); err != nil {
		return err
	}
	backup := configPath + ".bak"
	if err := os.WriteFile(backup, content, 0o600); err != nil {
		return fmt.Errorf("backup NCP config: %w", err)
	}
	if err := os.Rename(temporary, configPath); err != nil {
		return fmt.Errorf("replace NCP config: %w", err)
	}
	return nil
}
