package spec

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadValidSpec(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "shikari.yaml")
	content := `name: murphy
arch: aarch64
template: ./templates/hashibox.yaml
image: ./images/base.qcow2
network: lima:shared
ordered: true
rollback: true
cpus: 2
memory: 2GiB
disk: 40GiB
servers:
  count: 3
  memory: 4GiB
clients:
  count: 2
  cpus: 4
env:
  Z_VAR: two
  A_VAR: one
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	s, err := Load(path)
	if err != nil {
		t.Fatalf("Load = %v", err)
	}

	if s.Template != filepath.Join(dir, "templates", "hashibox.yaml") {
		t.Errorf("Template = %q, want resolved relative path", s.Template)
	}
	if s.Image != filepath.Join(dir, "images", "base.qcow2") {
		t.Errorf("Image = %q, want resolved relative path", s.Image)
	}

	c := s.ToCluster("x86_64")
	if c.Name != "murphy" || c.Arch != "aarch64" || c.NumServers != 3 || c.NumClients != 2 ||
		c.ServerMemory != "4GiB" || c.ClientCPUs != 4 || !c.Ordered || !c.Rollback {
		t.Errorf("ToCluster = %+v", c)
	}
	wantEnv := []string{"A_VAR=one", "Z_VAR=two"}
	if !reflect.DeepEqual(c.EnvVars, wantEnv) {
		t.Errorf("EnvVars = %v, want %v", c.EnvVars, wantEnv)
	}
}

func TestLoadValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{"missing name", "servers:\n  count: 1\n", "name is required"},
		{"zero nodes", "name: murphy\n", "at least one"},
		{"scenario and template", "name: murphy\nscenario: foo\ntemplate: bar\nservers:\n  count: 1\n", "cannot both be set"},
		{"unknown field", "name: murphy\nbogus: 1\nservers:\n  count: 1\n", "not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "shikari.yaml")
			if err := os.WriteFile(p, []byte(tt.content), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := Load(p)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Load(%s) = %v, want %q", tt.name, err, tt.wantErr)
			}
		})
	}
}

func TestLoadSpecWithNamedGroups(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "shikari.yaml")
	content := `name: murphy
groups:
  vault:
    count: 1
    template: ./vault.yaml
    cpus: 2
    memory: 4GiB
    env:
      VAULT_DEV: "1"
`
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	s, err := Load(p)
	if err != nil {
		t.Fatalf("Load = %v", err)
	}

	c := s.ToCluster("aarch64")
	if len(c.Groups) != 1 || c.Groups[0].Name != "vault" || c.Groups[0].Count != 1 ||
		c.Groups[0].Template != filepath.Join(dir, "vault.yaml") ||
		!reflect.DeepEqual(c.Groups[0].EnvVars, []string{"VAULT_DEV=1"}) {
		t.Errorf("Groups = %+v", c.Groups)
	}
}
