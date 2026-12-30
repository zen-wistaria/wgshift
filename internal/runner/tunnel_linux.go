package runner

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"

	"wgshift/internal/config"
)

func preflightTunnel(name string) error {
	for _, tool := range []string{"wg-quick", "wg"} {
		if _, err := exec.LookPath(tool); err != nil {
			return &Error{Code: "start_failed", Message: "install wireguard-tools (wg and wg-quick) first"}
		}
	}
	return nil
}

func startTunnel(ctx context.Context, path string) error {
	return exec.CommandContext(ctx, "wg-quick", "up", path).Run()
}

func tunnelReady(ctx context.Context, name string) bool {
	return exec.CommandContext(ctx, "wg", "show", name, "public-key").Run() == nil
}

func stopTunnel(ctx context.Context, name, path string) error {
	exists, err := interfaceExists(name)
	if err != nil || !exists {
		return err
	}
	// Refuse to disconnect a different tunnel reusing the name after a crash.
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !config.ValidWireGuard(string(data)) {
		return errors.New("invalid runtime WireGuard configuration")
	}
	var key string
	for line := range strings.SplitSeq(string(data), "\n") {
		line, _, _ = strings.Cut(line, "#")
		field, value, _ := strings.Cut(line, "=")
		if strings.EqualFold(strings.TrimSpace(field), "PrivateKey") {
			key = strings.TrimSpace(value)
			break
		}
	}
	derive := exec.CommandContext(ctx, "wg", "pubkey")
	derive.Stdin = strings.NewReader(key + "\n")
	want, err := derive.Output()
	if err != nil {
		return err
	}
	actual, err := exec.CommandContext(ctx, "wg", "show", name, "public-key").Output()
	if err != nil || len(want) == 0 || !bytes.Equal(actual, want) {
		return errors.New("WireGuard tunnel identity mismatch")
	}
	return exec.CommandContext(ctx, "wg-quick", "down", path).Run()
}
