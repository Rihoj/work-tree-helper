package ssh

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const defaultKeyName = "id_ed25519"

func AddDefaultKey(ttl string) error {
	if _, err := exec.LookPath("ssh-add"); err != nil {
		return errors.New("ssh-add not found in PATH")
	}

	if err := ensureAgent(); err != nil {
		return err
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("resolve home dir: %w", err)
	}

	keyPath := filepath.Join(homeDir, ".ssh", defaultKeyName)
	if _, err := os.Stat(keyPath); err != nil {
		return fmt.Errorf("ssh key not found: %s", keyPath)
	}

	args := []string{}
	if ttl != "" {
		args = append(args, "-t", ttl)
	}
	args = append(args, keyPath)

	cmd := exec.Command("ssh-add", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ssh-add failed: %w", err)
	}

	return nil
}

func ensureAgent() error {
	if os.Getenv("SSH_AUTH_SOCK") != "" {
		return nil
	}

	if _, err := exec.LookPath("ssh-agent"); err != nil {
		return errors.New("ssh-agent not found in PATH")
	}

	cmd := exec.Command("ssh-agent", "-s")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("ssh-agent failed: %w", err)
	}

	sock, ok := extractEnv(string(output), "SSH_AUTH_SOCK")
	if !ok {
		return errors.New("ssh-agent did not return SSH_AUTH_SOCK")
	}
	pid, ok := extractEnv(string(output), "SSH_AGENT_PID")
	if !ok {
		return errors.New("ssh-agent did not return SSH_AGENT_PID")
	}

	if err := os.Setenv("SSH_AUTH_SOCK", sock); err != nil {
		return fmt.Errorf("set SSH_AUTH_SOCK: %w", err)
	}
	if err := os.Setenv("SSH_AGENT_PID", pid); err != nil {
		return fmt.Errorf("set SSH_AGENT_PID: %w", err)
	}

	return nil
}

func extractEnv(output string, key string) (string, bool) {
	needle := key + "="
	idx := strings.Index(output, needle)
	if idx == -1 {
		return "", false
	}

	start := idx + len(needle)
	end := strings.Index(output[start:], ";")
	if end == -1 {
		return "", false
	}

	return output[start : start+end], true
}
