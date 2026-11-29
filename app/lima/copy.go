package lima

import (
	"context"
	"fmt"
	"os/exec"
)

// CopyLimaVMContext wraps `limactl copy` for a single VM operation.
func CopyLimaVMContext(ctx context.Context, vmName string, recursive bool, src string, dst string) error {
	args := []string{"copy"}
	if recursive {
		args = append(args, "--recursive")
	}
	args = append(args, src, dst)

	if err := runPrefixedLimaCmd(ctx, vmName, args...); err != nil {
		return fmt.Errorf("error copying %s -> %s on VM %s: %w", src, dst, vmName, err)
	}
	return nil
}

// ShowSSHConfigContext returns the SSH client config block for vmName via
// `limactl show-ssh --format config`.
func ShowSSHConfigContext(ctx context.Context, vmName string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	cmd := exec.CommandContext(ctx, "limactl", "show-ssh", "--format", "config", vmName)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("error getting SSH config for VM %s: %w", vmName, err)
	}
	return string(out), nil
}
