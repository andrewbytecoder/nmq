package common

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

type Command struct {
	Name  string
	Args  []string
	Dir   string
	Stdin string
}

type Runner interface {
	LookPath(file string) (string, error)
	Run(ctx context.Context, command Command) error
	Output(ctx context.Context, command Command) ([]byte, error)
}

type execRunner struct{ out io.Writer }

func NewExecRunner(out io.Writer) Runner { return &execRunner{out: out} }

func (r *execRunner) LookPath(file string) (string, error) { return exec.LookPath(file) }

func (r *execRunner) Run(ctx context.Context, command Command) error {
	_, _ = fmt.Fprintf(r.out, "$ %s\n", PrintableCommand(command))
	cmd := exec.CommandContext(ctx, command.Name, command.Args...)
	cmd.Dir = command.Dir
	if command.Stdin != "" {
		cmd.Stdin = strings.NewReader(command.Stdin)
	}
	cmd.Stdout = r.out
	cmd.Stderr = r.out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run %s: %w", command.Name, err)
	}
	return nil
}

func (r *execRunner) Output(ctx context.Context, command Command) ([]byte, error) {
	_, _ = fmt.Fprintf(r.out, "$ %s\n", PrintableCommand(command))
	cmd := exec.CommandContext(ctx, command.Name, command.Args...)
	cmd.Dir = command.Dir
	if command.Stdin != "" {
		cmd.Stdin = strings.NewReader(command.Stdin)
	}
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	err := cmd.Run()
	if output.Len() > 0 {
		_, _ = r.out.Write(output.Bytes())
	}
	if err != nil {
		return output.Bytes(), fmt.Errorf("run %s: %w", command.Name, err)
	}
	return output.Bytes(), nil
}

func PrintableCommand(command Command) string {
	parts := make([]string, 0, len(command.Args)+1)
	parts = append(parts, command.Name)
	for _, arg := range command.Args {
		if strings.ContainsAny(arg, " \t\n\"'") {
			parts = append(parts, fmt.Sprintf("%q", arg))
		} else {
			parts = append(parts, arg)
		}
	}
	return strings.Join(parts, " ")
}
