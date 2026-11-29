package cmd

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLicenseEnvVarKey(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"/home/user/.shikari/consul.hclic", "CONSUL_LICENSE"},
		{"/home/user/.shikari/nomad-ent.hclic", "NOMAD_ENT_LICENSE"},
		{"vault.prod.hclic", "VAULT_PROD_LICENSE"},
	}

	for _, tt := range tests {
		if got := licenseEnvVarKey(tt.path); got != tt.want {
			t.Errorf("licenseEnvVarKey(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}

func TestLoadLicense(t *testing.T) {
	dir := t.TempDir()
	consulPath := filepath.Join(dir, "consul.hclic")
	if err := os.WriteFile(consulPath, []byte("  secret-license-value \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	emptyPath := filepath.Join(dir, "nomad.hclic")
	if err := os.WriteFile(emptyPath, []byte("   \n\t "), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("loads license when unset", func(t *testing.T) {
		orig := cluster.EnvVars
		t.Cleanup(func() { cluster.EnvVars = orig })
		cluster.EnvVars = nil

		if err := loadLicense(consulPath); err != nil {
			t.Fatalf("loadLicense = %v", err)
		}
		want := []string{"CONSUL_LICENSE=secret-license-value"}
		if !reflect.DeepEqual(cluster.EnvVars, want) {
			t.Errorf("EnvVars = %v, want %v", cluster.EnvVars, want)
		}
	})

	t.Run("skips when exact env var is already set", func(t *testing.T) {
		orig := cluster.EnvVars
		t.Cleanup(func() { cluster.EnvVars = orig })
		cluster.EnvVars = []string{"CONSUL_LICENSE=manual-override"}

		if err := loadLicense(consulPath); err != nil {
			t.Fatalf("loadLicense = %v", err)
		}
		want := []string{"CONSUL_LICENSE=manual-override"}
		if !reflect.DeepEqual(cluster.EnvVars, want) {
			t.Errorf("EnvVars = %v, want %v", cluster.EnvVars, want)
		}
	})

	t.Run("does not skip on prefix collision", func(t *testing.T) {
		orig := cluster.EnvVars
		t.Cleanup(func() { cluster.EnvVars = orig })
		cluster.EnvVars = []string{"CONSUL_LICENSE_PATH=/tmp/lic"}

		if err := loadLicense(consulPath); err != nil {
			t.Fatalf("loadLicense = %v", err)
		}
		want := []string{"CONSUL_LICENSE_PATH=/tmp/lic", "CONSUL_LICENSE=secret-license-value"}
		if !reflect.DeepEqual(cluster.EnvVars, want) {
			t.Errorf("EnvVars = %v, want %v", cluster.EnvVars, want)
		}
	})

	t.Run("ignores empty license file", func(t *testing.T) {
		orig := cluster.EnvVars
		t.Cleanup(func() { cluster.EnvVars = orig })
		cluster.EnvVars = nil

		if err := loadLicense(emptyPath); err != nil {
			t.Fatalf("loadLicense(empty) = %v", err)
		}
		if len(cluster.EnvVars) != 0 {
			t.Errorf("EnvVars = %v, want empty", cluster.EnvVars)
		}
	})
}
