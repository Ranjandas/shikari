package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func installFakeLimaForWait(t *testing.T, status string, cloudInitOut string, failConsul bool) {
	t.Helper()
	dir := t.TempDir()
	consulExit := "0"
	if failConsul {
		consulExit = "1"
	}
	script := `#!/bin/sh
case "$1" in
list)
  echo '{"name":"murphy-srv-01","status":"` + status + `","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}'
  ;;
shell)
  shift 2
  case "$*" in
  *"ip -j"*)
    echo '[{"ifname":"lima0","addr_info":[{"family":"inet","local":"192.168.105.10"}]}]'
    ;;
  *"cloud-init"*)
    echo '` + cloudInitOut + `'
    ;;
  *"consul members"*)
    exit ` + consulExit + `
    ;;
  esac
  ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "limactl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestWaitForClusterReady(t *testing.T) {
	installFakeLimaForWait(t, "Running", "status: done", false)

	var out bytes.Buffer
	if err := waitForCluster(context.Background(), &out, "murphy", time.Second, 10*time.Millisecond, []string{"consul"}); err != nil {
		t.Fatalf("waitForCluster = %v", err)
	}
	if !strings.Contains(out.String(), "Cluster murphy is ready.") {
		t.Errorf("output = %q", out.String())
	}
}

func TestWaitFailsFastOnCloudInitError(t *testing.T) {
	installFakeLimaForWait(t, "Running", "status: error", false)

	var out bytes.Buffer
	err := waitForCluster(context.Background(), &out, "murphy", 5*time.Second, 10*time.Millisecond, nil)
	if err == nil || !strings.Contains(err.Error(), "provisioning failed") {
		t.Errorf("waitForCluster = %v, want provisioning failed error", err)
	}
}

func TestWaitTimesOutWhenNotReady(t *testing.T) {
	installFakeLimaForWait(t, "Running", "status: running", false)

	var out bytes.Buffer
	err := waitForCluster(context.Background(), &out, "murphy", 250*time.Millisecond, 20*time.Millisecond, nil)
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("waitForCluster = %v, want timeout error", err)
	}
}

func TestWaitTimesOutWhenProductUnhealthy(t *testing.T) {
	installFakeLimaForWait(t, "Running", "status: done", true)

	var out bytes.Buffer
	err := waitForCluster(context.Background(), &out, "murphy", 250*time.Millisecond, 20*time.Millisecond, []string{"consul"})
	if err == nil || !strings.Contains(err.Error(), "consul not healthy") {
		t.Errorf("waitForCluster = %v, want consul not healthy timeout", err)
	}
}
