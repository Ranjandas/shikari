package cmd

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/ranjandas/shikari/internal/limatest"
)

func TestCreateCommand(t *testing.T) {
	t.Run("refuses when prefix exists", func(t *testing.T) {
		limatest.Install(t, `{"name":"murphy-other","status":"Stopped","arch":"aarch64"}`)

		c := newCreateCmd()
		c.SetArgs([]string{"-n", "murphy", "-s", "1", "-t", "hashibox"})
		err := c.Execute()
		if err == nil || !strings.Contains(err.Error(), "already exists") {
			t.Errorf("create = %v, want already exists error", err)
		}
	})

	t.Run("creates cluster", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		fake := limatest.Install(t)

		c := newCreateCmd()
		c.SetArgs([]string{"-n", "murphy", "-s", "1", "-c", "1", "-t", "hashibox", "-a", "aarch64"})
		if err := c.Execute(); err != nil {
			t.Fatalf("create = %v", err)
		}

		calls := fake.Calls()
		if len(calls) != 2 {
			t.Fatalf("limactl calls = %v, want 2 spawns", calls)
		}
	})
}

func TestStartAndStopCommands(t *testing.T) {
	instances := []string{
		`{"name":"murphy-srv-01","status":"Stopped","arch":"aarch64","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
		`{"name":"murphy-cli-01","status":"Running","arch":"aarch64","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
	}

	t.Run("start starts only stopped instances", func(t *testing.T) {
		fake := limatest.Install(t, instances...)

		c := newStartCmd()
		c.SetArgs([]string{"-n", "murphy"})
		if err := c.Execute(); err != nil {
			t.Fatalf("start = %v", err)
		}

		want := [][]string{{"start", "murphy-srv-01"}}
		if got := fake.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %v, want %v", got, want)
		}
	})

	t.Run("start unknown cluster fails", func(t *testing.T) {
		limatest.Install(t)

		c := newStartCmd()
		c.SetArgs([]string{"-n", "ghost"})
		if err := c.Execute(); err == nil || !strings.Contains(err.Error(), "not found") {
			t.Errorf("start(ghost) = %v, want not found", err)
		}
	})

	t.Run("stop stops only running instances", func(t *testing.T) {
		fake := limatest.Install(t, instances...)

		c := newStopCmd()
		c.SetArgs([]string{"-n", "murphy"})
		if err := c.Execute(); err != nil {
			t.Fatalf("stop = %v", err)
		}

		want := [][]string{{"stop", "murphy-cli-01"}}
		if got := fake.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %v, want %v", got, want)
		}
	})

	t.Run("stop with none running prints notice", func(t *testing.T) {
		limatest.Install(t, instances[0])

		var out bytes.Buffer
		c := newStopCmd()
		c.SetOut(&out)
		c.SetArgs([]string{"-n", "murphy"})
		if err := c.Execute(); err != nil {
			t.Fatalf("stop = %v", err)
		}
		if !strings.Contains(out.String(), "No running instances") {
			t.Errorf("output = %q, want no running instances message", out.String())
		}
	})
}

func TestScaleCommand(t *testing.T) {
	t.Run("unknown cluster fails", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		limatest.Install(t)

		c := newScaleCmd()
		c.SetArgs([]string{"-n", "ghost", "-s", "2"})
		if err := c.Execute(); err == nil || !strings.Contains(err.Error(), "not found") {
			t.Errorf("scale(ghost) = %v, want not found", err)
		}
	})

	t.Run("inherits template and arch", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		fake := limatest.Install(t,
			`{"name":"murphy-srv-01","status":"Running","arch":"x86_64","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy","SHIKARI_TEMPLATE":"template://custom"}}}`,
		)

		c := newScaleCmd()
		c.SetArgs([]string{"-n", "murphy", "-s", "2"})
		if err := c.Execute(); err != nil {
			t.Fatalf("scale = %v", err)
		}

		calls := fake.Calls()
		if len(calls) != 1 {
			t.Fatalf("calls = %v, want 1", calls)
		}
		joined := strings.Join(calls[0], " ")
		if !strings.Contains(joined, "murphy-srv-02 template://custom --arch x86_64") {
			t.Errorf("call = %q, want inherited template and arch", joined)
		}
	})
}

func TestShellCommand(t *testing.T) {
	t.Run("missing arg fails", func(t *testing.T) {
		c := newShellCmd()
		c.SetArgs([]string{})
		if err := c.Execute(); err == nil || !strings.Contains(err.Error(), "no instance name") {
			t.Errorf("shell() = %v, want missing instance error", err)
		}
	})

	t.Run("stopped VM fails", func(t *testing.T) {
		limatest.Install(t, `{"name":"murphy-srv-01","status":"Stopped"}`)

		c := newShellCmd()
		c.SetArgs([]string{"murphy-srv-01"})
		if err := c.Execute(); err == nil || !strings.Contains(err.Error(), "no running instance") {
			t.Errorf("shell(stopped) = %v, want no running instance error", err)
		}
	})
}

func TestEnvProductRegistryFormatting(t *testing.T) {
	c := ClientConfigOpts{
		Name:       "murphy",
		TLS:        true,
		ACL:        true,
		Insecure:   true,
		serverAddr: "192.168.105.10",
		instances: []lima.LimaVM{
			{Name: "murphy-srv-01", Dir: "/lima/murphy-srv-01", Status: "Running"},
		},
	}

	gotConsul, err := c.getProductVariables("consul")
	if err != nil {
		t.Fatalf("consul = %v", err)
	}
	wantConsul := strings.Join([]string{
		"export CONSUL_HTTP_ADDR=https://192.168.105.10:8501",
		"export CONSUL_CACERT=/lima/murphy-srv-01/copied-from-guest/consul-agent-ca.pem",
		"export CONSUL_HTTP_TOKEN=root",
		"export CONSUL_HTTP_SSL_VERIFY=false",
	}, "\n")
	if gotConsul != wantConsul {
		t.Errorf("consul =\n%s\nwant:\n%s", gotConsul, wantConsul)
	}

	gotNomad, err := c.getProductVariables("nomad")
	if err != nil {
		t.Fatalf("nomad = %v", err)
	}
	if !strings.Contains(gotNomad, "export NOMAD_ADDR=https://192.168.105.10:4646") ||
		!strings.Contains(gotNomad, "export NOMAD_TOKEN=00000000-0000-0000-0000-000000000000") ||
		!strings.Contains(gotNomad, "export NOMAD_SKIP_VERIFY=true") {
		t.Errorf("nomad =\n%s", gotNomad)
	}

	c.Unset = true
	gotVaultUnset, err := c.getProductVariables("vault")
	if err != nil {
		t.Fatalf("vault unset = %v", err)
	}
	wantVaultUnset := "unset VAULT_ADDR\nunset VAULT_SKIP_VERIFY\nunset VAULT_CACERT"
	if gotVaultUnset != wantVaultUnset {
		t.Errorf("vault unset = %q, want %q", gotVaultUnset, wantVaultUnset)
	}
}
