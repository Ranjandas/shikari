package lima

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// SnapshotCreateContext creates a named Lima snapshot on vmName.
func SnapshotCreateContext(ctx context.Context, vmName string, tag string) error {
	if err := runPrefixedLimaCmd(ctx, vmName, "snapshot", "create", vmName, "--tag", tag); err != nil {
		return fmt.Errorf("error creating snapshot %q on VM %s: %w", tag, vmName, err)
	}

	outputMu.Lock()
	fmt.Printf("[%s] Snapshot %q created successfully.\n", vmName, tag)
	outputMu.Unlock()

	return nil
}

// SnapshotApplyContext restores a named Lima snapshot on vmName.
func SnapshotApplyContext(ctx context.Context, vmName string, tag string) error {
	if err := runPrefixedLimaCmd(ctx, vmName, "snapshot", "apply", vmName, "--tag", tag); err != nil {
		return fmt.Errorf("error applying snapshot %q on VM %s: %w", tag, vmName, err)
	}

	outputMu.Lock()
	fmt.Printf("[%s] Snapshot %q applied successfully.\n", vmName, tag)
	outputMu.Unlock()

	return nil
}

// SnapshotDeleteContext deletes a named Lima snapshot on vmName.
func SnapshotDeleteContext(ctx context.Context, vmName string, tag string) error {
	if err := runPrefixedLimaCmd(ctx, vmName, "snapshot", "delete", vmName, "--tag", tag); err != nil {
		return fmt.Errorf("error deleting snapshot %q on VM %s: %w", tag, vmName, err)
	}

	outputMu.Lock()
	fmt.Printf("[%s] Snapshot %q deleted successfully.\n", vmName, tag)
	outputMu.Unlock()

	return nil
}

// SnapshotListContext returns the snapshot tags on vmName.
func SnapshotListContext(ctx context.Context, vmName string) ([]string, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	cmd := exec.CommandContext(ctx, "limactl", "snapshot", "list", vmName, "--quiet")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("error listing snapshots on VM %s: %w", vmName, err)
	}

	var tags []string
	for _, line := range strings.Split(string(out), "\n") {
		if tag := strings.TrimSpace(line); tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags, nil
}
