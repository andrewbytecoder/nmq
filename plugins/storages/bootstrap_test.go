package storages

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	dpcore "github.com/andrewbytecoder/nmq/interfaces/dpcore"
	"github.com/andrewbytecoder/nmq/internal/config"
	"go.uber.org/zap"
)

func node(kind, ip string) dpcore.StorageBootstrapNode {
	return dpcore.StorageBootstrapNode{Type: kind, InternalIP: ip, User: "root", Password: "secret", SSHPort: 22}
}

type fakeClusterSSHRemote struct {
	host     string
	commands []string
	closed   bool
}

func (r *fakeClusterSSHRemote) RunCmdContext(_ context.Context, command string) ([]byte, error) {
	r.commands = append(r.commands, command)
	if command == ensureSSHKeyCommand {
		return []byte("ssh-rsa AAAA-" + r.host + " ncp@" + r.host + "\n"), nil
	}
	return nil, nil
}

func (r *fakeClusterSSHRemote) Close() error {
	r.closed = true
	return nil
}

func TestPrepareClusterSSHConfiguresEveryNodePair(t *testing.T) {
	originalFactory := newClusterSSHRemote
	t.Cleanup(func() { newClusterSSHRemote = originalFactory })
	remotes := make(map[string]*fakeClusterSSHRemote)
	newClusterSSHRemote = func(node dpcore.StorageBootstrapNode) (clusterSSHRemote, error) {
		remote := &fakeClusterSSHRemote{host: node.InternalIP}
		remotes[node.InternalIP] = remote
		return remote, nil
	}

	nodes := []dpcore.StorageBootstrapNode{
		node("MASTER", "10.0.0.1"), node("MASTER", "10.0.0.2"), node("NODE", "10.0.0.3"),
	}
	if err := prepareClusterSSH(context.Background(), nodes, zap.NewNop()); err != nil {
		t.Fatal(err)
	}
	if len(remotes) != 3 {
		t.Fatalf("connected remotes = %d, want 3", len(remotes))
	}
	for host, remote := range remotes {
		if !remote.closed {
			t.Errorf("remote %s was not closed", host)
		}
		if len(remote.commands) != 5 {
			t.Fatalf("remote %s commands = %d, want key+authorize+known-hosts+2 verifies: %#v", host, len(remote.commands), remote.commands)
		}
		if remote.commands[0] != ensureSSHKeyCommand || !strings.Contains(remote.commands[1], "authorized_keys") ||
			!strings.Contains(remote.commands[2], "ssh-keyscan") {
			t.Fatalf("remote %s setup commands = %#v", host, remote.commands[:3])
		}
		for _, command := range remote.commands[3:] {
			if !strings.Contains(command, "BatchMode=yes") || !strings.Contains(command, "PasswordAuthentication=no") {
				t.Fatalf("remote %s verification command = %q", host, command)
			}
		}
	}
}

func TestUniqueClusterSSHNodesRejectsConflictingCredentials(t *testing.T) {
	nodes := []dpcore.StorageBootstrapNode{node("NODE", "10.0.0.2"), node("NODE", "10.0.0.2")}
	nodes[1].Password = "different"
	if _, err := uniqueClusterSSHNodes(nodes); err == nil {
		t.Fatal("conflicting credentials were accepted")
	}
}

func TestPrepareClusterSSHSkipsPreconfiguredNodesWithoutCredentials(t *testing.T) {
	originalFactory := newClusterSSHRemote
	t.Cleanup(func() { newClusterSSHRemote = originalFactory })
	called := false
	newClusterSSHRemote = func(node dpcore.StorageBootstrapNode) (clusterSSHRemote, error) {
		called = true
		return nil, nil
	}
	nodes := []dpcore.StorageBootstrapNode{
		{Type: "MASTER", InternalIP: "10.0.0.1"},
		{Type: "MASTER", InternalIP: "10.0.0.2"},
	}
	if err := prepareClusterSSH(context.Background(), nodes, zap.NewNop()); err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("SSH factory was called without ConfigEnv credentials")
	}
}

func TestValidPublicKeyLineAcceptsCommonOpenSSHKeys(t *testing.T) {
	for _, key := range []string{
		"ssh-rsa AAAA test",
		"ssh-ed25519 AAAA test",
		"ecdsa-sha2-nistp521 AAAA test",
		"sk-ssh-ed25519@openssh.com AAAA test",
	} {
		if !validPublicKeyLine(key) {
			t.Errorf("validPublicKeyLine(%q) = false", key)
		}
	}
	for _, key := range []string{"", "not-a-key", "invalid AAAA"} {
		if validPublicKeyLine(key) {
			t.Errorf("validPublicKeyLine(%q) = true", key)
		}
	}
}

func TestPlanRQLiteInstances(t *testing.T) {
	tests := []struct {
		name  string
		nodes []dpcore.StorageBootstrapNode
		want  []string
		ports []int
	}{
		{name: "one master", nodes: []dpcore.StorageBootstrapNode{node("MASTER", "10.0.0.1")}, want: []string{"10.0.0.1"}, ports: []int{4001}},
		{name: "one master one node", nodes: []dpcore.StorageBootstrapNode{node("NODE", "10.0.0.2"), node("MASTER", "10.0.0.1")}, want: []string{"10.0.0.1", "10.0.0.2", "10.0.0.2"}, ports: []int{4001, 4001, 4003}},
		{name: "one master two nodes", nodes: []dpcore.StorageBootstrapNode{node("NODE", "10.0.0.3"), node("MASTER", "10.0.0.1"), node("NODE", "10.0.0.2")}, want: []string{"10.0.0.1", "10.0.0.2", "10.0.0.3"}, ports: []int{4001, 4001, 4001}},
		{name: "two masters", nodes: []dpcore.StorageBootstrapNode{node("NODE", "10.0.0.3"), node("MASTER", "10.0.0.2"), node("MASTER", "10.0.0.1")}, want: []string{"10.0.0.1", "10.0.0.2", "10.0.0.3"}, ports: []int{4001, 4001, 4001}},
		{name: "three masters", nodes: []dpcore.StorageBootstrapNode{node("MASTER", "10.0.0.3"), node("MASTER", "10.0.0.1"), node("MASTER", "10.0.0.2")}, want: []string{"10.0.0.1", "10.0.0.2", "10.0.0.3"}, ports: []int{4001, 4001, 4001}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := planRQLiteInstances(test.nodes, 4001, 4002)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(test.want) {
				t.Fatalf("instances = %#v", got)
			}
			for index := range got {
				if got[index].Node.InternalIP != test.want[index] || got[index].HTTPPort != test.ports[index] || got[index].ID != index+1 {
					t.Fatalf("instance %d = %#v", index, got[index])
				}
			}
		})
	}
}

func TestUpdateDatabaseConfigPreservesOtherSections(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ncp.yaml")
	if err := os.WriteFile(path, []byte("runtime_env: host\nserver:\n  http:\n    port: 12175\ndatabase:\n  type: rqlite\n  port: 4001\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config.DatabaseConfig{Type: "rqlite", EnableInstall: true, Port: 4001, RaftPort: 4002, Addresses: []string{"http://10.0.0.1:4001"}}
	if err := updateDatabaseConfig(path, cfg); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	for _, expected := range []string{"runtime_env: host", "port: 12175", "http://10.0.0.1:4001", "raft_port: 4002"} {
		if !strings.Contains(text, expected) {
			t.Fatalf("config missing %q:\n%s", expected, text)
		}
	}
	if !strings.Contains(text, "database:\n  addresses:") || strings.Contains(text, "database:\n    addresses:") {
		t.Fatalf("database config does not use two-space YAML indentation:\n%s", text)
	}
}

func TestPrioritizeLocalMaster(t *testing.T) {
	nodes := []dpcore.StorageBootstrapNode{node("MASTER", "10.0.0.1"), node("NODE", "10.0.0.3"), node("MASTER", "10.0.0.2")}
	nodes[2].ExternalIP = "192.0.2.2"
	got, err := prioritizeLocalMaster(nodes, "10.0.0.2")
	if err != nil {
		t.Fatal(err)
	}
	if got[0].InternalIP != "10.0.0.2" || got[1].InternalIP != "10.0.0.1" {
		t.Fatalf("order = %#v", got)
	}
	if _, err := prioritizeLocalMaster(nodes, "10.0.0.3"); err == nil {
		t.Fatal("expected local NODE rejection")
	}
	got, err = prioritizeLocalMaster(nodes, "192.0.2.2")
	if err != nil || got[0].InternalIP != "10.0.0.2" {
		t.Fatalf("external IP match order=%#v err=%v", got, err)
	}
}
