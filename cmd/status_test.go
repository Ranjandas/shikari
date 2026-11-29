package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func installFakeLimaForStatus(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	script := `#!/bin/sh
case "$1" in
list)
  echo '{"name":"murphy-srv-01","status":"Running","arch":"aarch64","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy","SHIKARI_SCENARIO_NAME":"nomad-consul"}}}'
  echo '{"name":"murphy-cli-01","status":"Stopped","arch":"aarch64","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy","SHIKARI_SCENARIO_NAME":"nomad-consul"}}}'
  ;;
shell)
  shift 2
  case "$*" in
  *"ip -j"*)
    echo '[{"ifname":"lima0","addr_info":[{"family":"inet","local":"192.168.105.10"}]}]'
    ;;
  *"for p in consul"*)
    printf "consul\nnomad\n"
    ;;
  *"consul members"*)
    echo "Node  Address  Status"
    ;;
  *"nomad node status"*)
    echo "ID  Name  Status"
    ;;
  *"vault status"*)
    echo "Vault is sealed" >&2
    exit 2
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

func TestStatusAutoDetectJSON(t *testing.T) {
	installFakeLimaForStatus(t)

	var out bytes.Buffer
	if err := runStatus(context.Background(), &out, "murphy", nil, "json"); err != nil {
		t.Fatalf("runStatus = %v", err)
	}

	var got clusterStatus
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}

	if got.Cluster != "murphy" || got.Scenario != "nomad-consul" {
		t.Errorf("header = %+v", got)
	}
	if len(got.Nodes) != 2 || got.Nodes[1].IP != "192.168.105.10" {
		t.Errorf("nodes = %+v", got.Nodes)
	}
	if len(got.Products) != 2 || got.Products[0].Name != "consul" || got.Products[0].Status != "healthy" ||
		got.Products[1].Name != "nomad" || got.Products[1].Status != "healthy" {
		t.Errorf("products = %+v", got.Products)
	}
}

func TestStatusExplicitProductsTable(t *testing.T) {
	installFakeLimaForStatus(t)

	var out bytes.Buffer
	if err := runStatus(context.Background(), &out, "murphy", []string{"vault"}, "table"); err != nil {
		t.Fatalf("runStatus = %v", err)
	}

	s := out.String()
	if !strings.Contains(s, "Cluster: murphy (scenario: nomad-consul)") ||
		!strings.Contains(s, "--- vault (unhealthy) ---") ||
		!strings.Contains(s, "Vault is sealed") {
		t.Errorf("table output =\n%s", s)
	}
}
