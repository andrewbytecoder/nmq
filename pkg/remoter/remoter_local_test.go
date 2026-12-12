package remoter

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalRemoterUsesSharedWorkTreeWithoutCopying(t *testing.T) {
	workDir := t.TempDir()
	remoteWorkDir := filepath.Join(t.TempDir(), "home", "dp")
	localDir := filepath.Join(workDir, "packages", "YsP-31")
	localFile := filepath.Join(localDir, "manifest", "svc.yaml")
	if err := os.MkdirAll(filepath.Dir(localFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(localFile, []byte("payload"), 0o640); err != nil {
		t.Fatal(err)
	}

	r := NewLocalRemoter("local", "MASTER", workDir, remoteWorkDir)
	remoteDir := filepath.Join(remoteWorkDir, "packages", "YsP-31")
	remoteFile := filepath.Join(remoteDir, "manifest", "svc.yaml")
	if err := r.UploadDir(localDir, remoteDir); err != nil {
		t.Fatalf("UploadDir() error = %v", err)
	}
	if err := r.UploadFile(localFile, remoteFile); err != nil {
		t.Fatalf("UploadFile() error = %v", err)
	}
	if _, err := os.Stat(remoteWorkDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("remote work directory was created, stat error = %v", err)
	}

	exists, err := r.PathExists(remoteFile)
	if err != nil || !exists {
		t.Fatalf("PathExists() = %v, %v", exists, err)
	}
	content, err := r.ReadFile(remoteFile)
	if err != nil || string(content) != "payload" {
		t.Fatalf("ReadFile() = %q, %v", content, err)
	}

	if err := r.DeleteFile(remoteFile); err != nil {
		t.Fatalf("remote logical DeleteFile() error = %v", err)
	}
	if _, err := os.Stat(localFile); err != nil {
		t.Fatalf("remote logical delete removed local file: %v", err)
	}
	if err := r.DeleteDir(remoteDir); err != nil {
		t.Fatalf("remote logical DeleteDir() error = %v", err)
	}
	if _, err := os.Stat(localDir); err != nil {
		t.Fatalf("remote logical delete removed local dir: %v", err)
	}

	writtenRemotePath := filepath.Join(remoteDir, "written.txt")
	if err := r.WriteFile(writtenRemotePath, []byte("written"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	writtenLocalPath := filepath.Join(localDir, "written.txt")
	if _, err := os.Stat(writtenLocalPath); err != nil {
		t.Fatalf("WriteFile() did not use work.dir: %v", err)
	}
}

func TestLocalRemoterRejectsUnexpectedCopyTarget(t *testing.T) {
	workDir := t.TempDir()
	remoteWorkDir := filepath.Join(t.TempDir(), "home", "dp")
	localFile := filepath.Join(workDir, "source.txt")
	if err := os.WriteFile(localFile, []byte("payload"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := NewLocalRemoter("local", "MASTER", workDir, remoteWorkDir)
	if err := r.UploadFile(localFile, filepath.Join(remoteWorkDir, "other.txt")); err == nil {
		t.Fatal("UploadFile() error = nil for mismatched shared path")
	}
}

func TestLocalRemoterRunCmd(t *testing.T) {
	r := NewLocalRemoter("local", "MASTER", t.TempDir(), filepath.Join(t.TempDir(), "home", "dp"))
	out, err := r.RunCmd("echo local-remoter")
	if err != nil {
		t.Fatalf("RunCmd() error = %v", err)
	}
	if len(out) == 0 {
		t.Fatal("RunCmd() returned empty output")
	}
}

func TestLocalRemoterMapsEquivalentRootsWithTrailingSlash(t *testing.T) {
	workDir := filepath.Join(t.TempDir(), "home", "ncp")
	remoteWorkDir := workDir + string(filepath.Separator)
	r := NewLocalRemoter("local", "MASTER", workDir, remoteWorkDir)
	remoteScript := filepath.Join(remoteWorkDir, "packages", "YsP-10", "install_k8s.sh")
	command := "sh '" + filepath.ToSlash(remoteScript) + "'"
	mapped := r.mapCommandPaths(command)
	want := "sh '" + filepath.ToSlash(filepath.Join(workDir, "packages", "YsP-10", "install_k8s.sh")) + "'"
	if mapped != want {
		t.Fatalf("mapCommandPaths() = %q, want %q", mapped, want)
	}
}

func TestResolveSharedWorkPath(t *testing.T) {
	workDir := filepath.Join("manifest", "dpproxy")
	remoteWorkDir := filepath.FromSlash("/home/dp")
	remotePath := filepath.Join(remoteWorkDir, "packages", "YsP-31", "svc.yaml")
	resolved, mapped, err := ResolveSharedWorkPath(workDir, remoteWorkDir, remotePath)
	if err != nil {
		t.Fatalf("ResolveSharedWorkPath() error = %v", err)
	}
	if !mapped || resolved != filepath.Join(workDir, "packages", "YsP-31", "svc.yaml") {
		t.Fatalf("resolved/mapped = %q/%v", resolved, mapped)
	}
}
