package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ranjandas/shikari/internal/limatest"
)

func TestUpAndDownCommands(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	dir := t.TempDir()
	specPath := filepath.Join(dir, "shikari.yaml")
	specContent := `name: murphy
arch: aarch64
template: hashibox
servers:
  count: 2
clients:
  count: 1
env:
  CONSUL_DC: dc1
`
	if err := os.WriteFile(specPath, []byte(specContent), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("up creates new cluster", func(t *testing.T) {
		fake := limatest.Install(t)
		c := newUpCmd()
		c.SetArgs([]string{"-f", specPath})
		if err := c.Execute(); err != nil {
			t.Fatalf("up = %v", err)
		}

		calls := fake.Calls()
		if len(calls) != 3 {
			t.Fatalf("calls = %v, want 3 spawns", calls)
		}
	})

	t.Run("up reconciles existing cluster", func(t *testing.T) {
		fake := limatest.Install(t,
			`{"name":"murphy-srv-01","status":"Stopped","arch":"aarch64","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy","SHIKARI_TEMPLATE":"template://hashibox"}}}`,
			`{"name":"murphy-cli-01","status":"Running","arch":"aarch64","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy","SHIKARI_TEMPLATE":"template://hashibox"}}}`,
		)
		c := newUpCmd()
		c.SetArgs([]string{"-f", specPath})
		if err := c.Execute(); err != nil {
			t.Fatalf("up reconcile = %v", err)
		}

		calls := fake.Calls()
		// Expect starting murphy-srv-01 and spawning murphy-srv-02
		if len(calls) != 2 {
			t.Fatalf("calls = %v, want 2 (start srv-01 + spawn srv-02)", calls)
		}
		if calls[0][0] != "start" || calls[0][1] != "--name" || calls[0][2] != "murphy-srv-02" {
			t.Errorf("call[0] = %v, want spawn murphy-srv-02", calls[0])
		}
		if !reflect.DeepEqual(calls[1], []string{"start", "murphy-srv-01"}) {
			t.Errorf("call[1] = %v, want start murphy-srv-01", calls[1])
		}
	})

	t.Run("up reports already up to date", func(t *testing.T) {
		limatest.Install(t,
			`{"name":"murphy-srv-01","status":"Running","arch":"aarch64","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
			`{"name":"murphy-srv-02","status":"Running","arch":"aarch64","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
			`{"name":"murphy-cli-01","status":"Running","arch":"aarch64","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
		)
		var out bytes.Buffer
		c := newUpCmd()
		c.SetOut(&out)
		c.SetArgs([]string{"-f", specPath})
		if err := c.Execute(); err != nil {
			t.Fatalf("up up-to-date = %v", err)
		}
		if !strings.Contains(out.String(), "already up to date") {
			t.Errorf("output = %q", out.String())
		}
	})

	t.Run("down stops running VMs and deletes all", func(t *testing.T) {
		fake := limatest.Install(t,
			`{"name":"murphy-srv-01","status":"Running","arch":"aarch64","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
			`{"name":"murphy-cli-01","status":"Stopped","arch":"aarch64","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
		)
		c := newDownCmd()
		c.SetArgs([]string{"-f", specPath})
		if err := c.Execute(); err != nil {
			t.Fatalf("down = %v", err)
		}

		want := [][]string{
			{"delete", "murphy-cli-01"},
			{"delete", "murphy-srv-01"},
			{"stop", "murphy-srv-01"},
		}
		if got := fake.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("down calls = %v, want %v", got, want)
		}
	})
}
