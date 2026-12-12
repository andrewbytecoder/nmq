package remoter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/andrewbytecoder/nmq/pkg/files"
)

// LocalRemoter adapts remote logical paths to NCP's shared local work tree.
// Upload operations are validation-only: no files are copied to remoteWorkDir.
type LocalRemoter struct {
	host          string
	nodeType      string
	workDir       string
	remoteWorkDir string
}

var _ IRemoter = (*LocalRemoter)(nil)

func NewLocalRemoter(host, nodeType, workDir, remoteWorkDir string) *LocalRemoter {
	return &LocalRemoter{host: host, nodeType: nodeType, workDir: workDir, remoteWorkDir: remoteWorkDir}
}

func (r *LocalRemoter) GetNodeType() string { return r.nodeType }
func (r *LocalRemoter) GetHost() string     { return r.host }
func (r *LocalRemoter) Connect() error      { return nil }
func (r *LocalRemoter) Close() error        { return nil }

func (r *LocalRemoter) RunCmd(cmd string) ([]byte, error) {
	return r.RunCmdContext(context.Background(), cmd)
}

func (r *LocalRemoter) RunCmds(cmds ...string) ([]byte, error) {
	return r.RunCmdsContext(context.Background(), cmds...)
}

func (r *LocalRemoter) RunCmdContext(ctx context.Context, cmd string) ([]byte, error) {
	cmd = r.mapCommandPaths(cmd)
	var command *exec.Cmd
	if runtime.GOOS == "windows" {
		command = exec.CommandContext(ctx, "cmd", "/C", cmd)
	} else {
		command = exec.CommandContext(ctx, "/bin/sh", "-c", cmd)
	}
	out, err := command.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("run local command failed: %w", err)
	}
	return out, nil
}

func (r *LocalRemoter) RunCmdsContext(ctx context.Context, cmds ...string) ([]byte, error) {
	return r.RunCmdContext(ctx, strings.Join(cmds, " && "))
}

func (r *LocalRemoter) UploadFile(localPath, remotePath string) error {
	info, err := os.Stat(localPath)
	if err != nil {
		return fmt.Errorf("stat local file %q failed: %w", localPath, err)
	}
	if info.IsDir() {
		return fmt.Errorf("local path %q is a directory", localPath)
	}
	return r.validateSharedPath(localPath, remotePath)
}

func (r *LocalRemoter) UploadDir(localDir, remoteDir string) error {
	info, err := os.Stat(localDir)
	if err != nil {
		return fmt.Errorf("stat local dir %q failed: %w", localDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("local path %q is not a directory", localDir)
	}
	return r.validateSharedPath(localDir, remoteDir)
}

func (r *LocalRemoter) DownloadFile(remotePath, localPath string) error {
	sourcePath, _, err := ResolveSharedWorkPath(r.workDir, r.remoteWorkDir, remotePath)
	if err != nil {
		return err
	}
	if sameLocalPath(sourcePath, localPath) {
		return nil
	}
	return files.CopyPath(sourcePath, localPath)
}

func (r *LocalRemoter) PathExists(targetPath string) (bool, error) {
	resolvedPath, _, err := ResolveSharedWorkPath(r.workDir, r.remoteWorkDir, targetPath)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(resolvedPath)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, fmt.Errorf("stat local path %q failed: %w", resolvedPath, err)
}

func (r *LocalRemoter) CrateRemoteDir(targetDir string) error {
	resolvedPath, remoteLogicalPath, err := ResolveSharedWorkPath(r.workDir, r.remoteWorkDir, targetDir)
	if err != nil || remoteLogicalPath {
		return err
	}
	return os.MkdirAll(resolvedPath, 0o755)
}

func (r *LocalRemoter) DeleteFile(targetPath string) error {
	resolvedPath, remoteLogicalPath, err := ResolveSharedWorkPath(r.workDir, r.remoteWorkDir, targetPath)
	if err != nil || remoteLogicalPath {
		return err
	}
	info, err := os.Stat(resolvedPath)
	if err != nil {
		return fmt.Errorf("stat local file %q failed: %w", resolvedPath, err)
	}
	if info.IsDir() {
		return fmt.Errorf("local path %q is a directory", resolvedPath)
	}
	return os.Remove(resolvedPath)
}

func (r *LocalRemoter) DeleteDir(targetPath string) error {
	resolvedPath, remoteLogicalPath, err := ResolveSharedWorkPath(r.workDir, r.remoteWorkDir, targetPath)
	if err != nil || remoteLogicalPath {
		return err
	}
	info, err := os.Stat(resolvedPath)
	if err != nil {
		return fmt.Errorf("stat local dir %q failed: %w", resolvedPath, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("local path %q is not a directory", resolvedPath)
	}
	return os.RemoveAll(resolvedPath)
}

func (r *LocalRemoter) WriteFile(targetPath string, content []byte, perm os.FileMode) error {
	resolvedPath, _, err := ResolveSharedWorkPath(r.workDir, r.remoteWorkDir, targetPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(resolvedPath), 0o755); err != nil {
		return fmt.Errorf("create local parent dir for %q failed: %w", resolvedPath, err)
	}
	return os.WriteFile(resolvedPath, content, normalizePerm(perm))
}

func (r *LocalRemoter) ReadFile(targetPath string) ([]byte, error) {
	resolvedPath, _, err := ResolveSharedWorkPath(r.workDir, r.remoteWorkDir, targetPath)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(resolvedPath)
}

func (r *LocalRemoter) validateSharedPath(localPath, remotePath string) error {
	resolvedPath, remoteLogicalPath, err := ResolveSharedWorkPath(r.workDir, r.remoteWorkDir, remotePath)
	if err != nil {
		return err
	}
	if !remoteLogicalPath || !sameLocalPath(localPath, resolvedPath) {
		return fmt.Errorf("local mode does not copy %q to %q; expected shared path %q", localPath, remotePath, resolvedPath)
	}
	return nil
}

func (r *LocalRemoter) mapCommandPaths(cmd string) string {
	if r.remoteWorkDir == "" {
		return cmd
	}
	localRoot, err := filepath.Abs(filepath.Clean(r.workDir))
	if err != nil {
		localRoot = filepath.Clean(r.workDir)
	}
	remoteRoot := filepath.Clean(r.remoteWorkDir)

	remoteSlash := strings.TrimSuffix(filepath.ToSlash(remoteRoot), "/")
	localSlash := strings.TrimSuffix(filepath.ToSlash(localRoot), "/")
	cmd = strings.ReplaceAll(cmd, remoteSlash+"/", localSlash+"/")

	remoteNative := strings.TrimSuffix(remoteRoot, string(filepath.Separator))
	localNative := strings.TrimSuffix(localRoot, string(filepath.Separator))
	if remoteNative != remoteSlash {
		cmd = strings.ReplaceAll(cmd, remoteNative+string(filepath.Separator), localNative+string(filepath.Separator))
	}
	return cmd
}

// ResolveSharedWorkPath maps a logical remote work path to the corresponding
// path under NCP's local work directory.
func ResolveSharedWorkPath(workDir, remoteWorkDir, targetPath string) (string, bool, error) {
	if workDir == "" || remoteWorkDir == "" {
		return filepath.Clean(targetPath), false, fmt.Errorf("work.dir and remoter.work.dir are required when SSH is disabled")
	}
	remoteRoot := filepath.Clean(filepath.FromSlash(remoteWorkDir))
	target := filepath.Clean(filepath.FromSlash(targetPath))
	relativePath, err := filepath.Rel(remoteRoot, target)
	if err != nil {
		return "", false, err
	}
	if relativePath == "." {
		return filepath.Clean(workDir), true, nil
	}
	if relativePath != ".." && !strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) {
		return filepath.Join(workDir, relativePath), true, nil
	}
	return target, false, nil
}

func sameLocalPath(left, right string) bool {
	leftPath, leftErr := filepath.Abs(left)
	rightPath, rightErr := filepath.Abs(right)
	if leftErr != nil || rightErr != nil {
		return filepath.Clean(left) == filepath.Clean(right)
	}
	return leftPath == rightPath
}
