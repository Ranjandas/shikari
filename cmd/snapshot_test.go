package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ranjandas/shikari/internal/limatest"
)

func TestSnapshotCreateApplyDelete(t *testing.T) {
	instances := []string{
		`{"name":"murphy-srv-01","status":"Running","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
		`{"name":"murphy-cli-01","status":"Running","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
	}

	t.Run("create with --tag", func(t *testing.T) {
		fake := limatest.Install(t, instances...)
		c := newSnapshotCmd()
		c.SetArgs([]string{"create", "-n", "murphy", "--tag", "clean"})
		if err := c.Execute(); err != nil {
			t.Fatalf("snapshot create = %v", err)
		}

		want := [][]string{
			{"snapshot", "create", "murphy-cli-01", "--tag", "clean"},
			{"snapshot", "create", "murphy-srv-01", "--tag", "clean"},
		}
		if got := fake.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %v, want %v", got, want)
		}
	})

	t.Run("restore alias with positional tag", func(t *testing.T) {
		fake := limatest.Install(t, instances...)
		c := newSnapshotCmd()
		c.SetArgs([]string{"restore", "-n", "murphy", "clean"})
		if err := c.Execute(); err != nil {
			t.Fatalf("snapshot restore = %v", err)
		}

		want := [][]string{
			{"snapshot", "apply", "murphy-cli-01", "--tag", "clean"},
			{"snapshot", "apply", "murphy-srv-01", "--tag", "clean"},
		}
		if got := fake.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %v, want %v", got, want)
		}
	})

	t.Run("delete", func(t *testing.T) {
		fake := limatest.Install(t, instances...)
		c := newSnapshotCmd()
		c.SetArgs([]string{"delete", "-n", "murphy", "--tag", "clean"})
		if err := c.Execute(); err != nil {
			t.Fatalf("snapshot delete = %v", err)
		}

		want := [][]string{
			{"snapshot", "delete", "murphy-cli-01", "--tag", "clean"},
			{"snapshot", "delete", "murphy-srv-01", "--tag", "clean"},
		}
		if got := fake.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %v, want %v", got, want)
		}
	})

	t.Run("missing tag fails", func(t *testing.T) {
		limatest.Install(t, instances...)
		c := newSnapshotCmd()
		c.SetArgs([]string{"create", "-n", "murphy"})
		if err := c.Execute(); err == nil || !strings.Contains(err.Error(), "tag is required") {
			t.Errorf("create without tag = %v, want tag required error", err)
		}
	})
}

func TestSnapshotListJSON(t *testing.T) {
	dir := t.TempDir()
	script := `#!/bin/sh
case "$1" in
list)
  echo '{"name":"murphy-srv-01","status":"Running","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}'
  ;;
snapshot)
  if [ "$2" = "list" ]; then
    printf "clean\npre-upgrade\n"
  fi
  ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "limactl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	var out bytes.Buffer
	c := newSnapshotCmd()
	c.SetOut(&out)
	c.SetArgs([]string{"list", "-n", "murphy", "-o", "json"})
	if err := c.Execute(); err != nil {
		t.Fatalf("snapshot list = %v", err)
	}

	var got []vmSnapshots
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	want := []vmSnapshots{{VM: "murphy-srv-01", Snapshots: []string{"clean", "pre-upgrade"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("snapshot list = %+v, want %+v", got, want)
	}
}
