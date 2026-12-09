package procutil

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// Run executes a command with a timeout and returns trimmed combined output.
func Run(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func RunShell(timeout time.Duration, script string) (string, error) {
	return Run(timeout, "/bin/sh", "-c", script)
}

func Exists(bin string) bool {
	_, err := exec.LookPath(bin)
	return err == nil
}
