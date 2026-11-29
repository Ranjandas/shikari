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

func TestCopyCommand(t *testing.T) {
	instances := []string{
		`{"name":"murphy-srv-01","status":"Running","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
		`{"name":"murphy-srv-02","status":"Running","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
		`{"name":"murphy-cli-01","status":"Running","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
	}

	t.Run("broadcast upload to servers", func(t *testing.T) {
		fake := limatest.Install(t, instances...)
		c := newCopyCmd()
		c.SetArgs([]string{"-n", "murphy", "-s", "-r", "./conf", ":/tmp/conf"})
		if err := c.Execute(); err != nil {
			t.Fatalf("copy = %v", err)
		}

		want := [][]string{
			{"copy", "--recursive", "./conf", "murphy-srv-01:/tmp/conf"},
			{"copy", "--recursive", "./conf", "murphy-srv-02:/tmp/conf"},
		}
		if got := fake.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %v, want %v", got, want)
		}
	})

	t.Run("single instance download using short name", func(t *testing.T) {
		fake := limatest.Install(t, instances...)
		c := newCopyCmd()
		c.SetArgs([]string{"-n", "murphy", "srv-01:/etc/hosts", "./hosts"})
		if err := c.Execute(); err != nil {
			t.Fatalf("copy = %v", err)
		}

		want := [][]string{{"copy", "murphy-srv-01:/etc/hosts", "./hosts"}}
		if got := fake.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %v, want %v", got, want)
		}
	})

	t.Run("direct full VM name without -n", func(t *testing.T) {
		fake := limatest.Install(t, instances...)
		c := newCopyCmd()
		c.SetArgs([]string{"./app.hcl", "murphy-cli-01:/tmp/app.hcl"})
		if err := c.Execute(); err != nil {
			t.Fatalf("copy = %v", err)
		}

		want := [][]string{{"copy", "./app.hcl", "murphy-cli-01:/tmp/app.hcl"}}
		if got := fake.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %v, want %v", got, want)
		}
	})

	t.Run("rejects download from multiple targets", func(t *testing.T) {
		limatest.Install(t, instances...)
		c := newCopyCmd()
		c.SetArgs([]string{"-n", "murphy", "-s", ":/etc/hosts", "./hosts"})
		if err := c.Execute(); err == nil || !strings.Contains(err.Error(), "multiple VMs") {
			t.Errorf("copy multi-src = %v, want multiple VMs error", err)
		}
	})
}

func TestSSHConfigCommand(t *testing.T) {
	dir := t.TempDir()
	script := `#!/bin/sh
case "$1" in
list)
  echo '{"name":"murphy-srv-02","status":"Running","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}'
  echo '{"name":"murphy-srv-01","status":"Running","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}'
  ;;
show-ssh)
  echo "Host lima-$4"
  echo "  Hostname 127.0.0.1"
  ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "limactl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	var out bytes.Buffer
	c := newSSHConfigCmd()
	c.SetOut(&out)
	c.SetArgs([]string{"-n", "murphy"})
	if err := c.Execute(); err != nil {
		t.Fatalf("ssh-config = %v", err)
	}

	got := out.String()
	want := "Host lima-murphy-srv-01\n  Hostname 127.0.0.1\n\nHost lima-murphy-srv-02\n  Hostname 127.0.0.1\n"
	if got != want {
		t.Errorf("ssh-config =\n%q\nwant:\n%q", got, want)
	}
}
