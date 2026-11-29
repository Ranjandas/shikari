package shikari

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ranjandas/shikari/app/lima"
	"github.com/ranjandas/shikari/internal/limatest"
)

// instance is a `limactl list --json` line for a VM of the murphy cluster.
func instance(name string, status string) string {
	return fmt.Sprintf(`{"name":%q,"status":%q,"arch":"aarch64","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`, name, status)
}

// startedVMs returns the names of the VMs `limactl start --name` was called for.
func startedVMs(calls [][]string) []string {
	var names []string
	for _, call := range calls {
		if len(call) > 2 && call[0] == "start" && call[1] == "--name" {
			names = append(names, call[2])
		}
	}
	return names
}

// injectedEnv returns the .env values the --set expression of vmName sets.
func injectedEnv(t *testing.T, calls [][]string, vmName string) map[string]string {
	t.Helper()

	var expression string
	for _, call := range calls {
		if len(call) > 2 && call[0] == "start" && call[2] == vmName {
			for i, arg := range call {
				if arg == "--set" && i+1 < len(call) {
					expression = call[i+1]
				}
			}
		}
	}

	injected := map[string]string{}
	for path, value := range assignments(t, expression) {
		if key, ok := strings.CutPrefix(path, ".env."); ok {
			injected[key] = value
		}
	}

	return injected
}

func TestCreateClusterSpawnsEachVM(t *testing.T) {
	fake := limatest.Install(t)

	c := ShikariCluster{Name: "murphy", Arch: "aarch64", NumServers: 2, NumClients: 1, Template: "hashibox", EnvVars: []string{"CONSUL_LICENSE=a 'quoted' license"}}
	if err := c.CreateCluster(false); err != nil {
		t.Fatalf("CreateCluster = %v", err)
	}

	calls := fake.Calls()
	if got, want := startedVMs(calls), []string{"murphy-cli-01", "murphy-srv-01", "murphy-srv-02"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("started %v, want %v", got, want)
	}

	for _, call := range calls {
		joined := strings.Join(call, " ")
		if !strings.Contains(joined, "template://hashibox --arch aarch64 --tty=false --set") {
			t.Errorf("limactl %s: want the template and arch", joined)
		}
		if strings.Contains(joined, "quoted") || strings.Contains(joined, "env(") {
			t.Errorf("limactl %s: want the values base64 encoded, without env operations", joined)
		}
	}

	env := injectedEnv(t, calls, "murphy-cli-01")
	want := map[string]string{
		"SHIKARI_CLUSTER_NAME":  "murphy",
		"SHIKARI_TEMPLATE":      "template://hashibox",
		"SHIKARI_SCENARIO_NAME": "hashibox",
		"SHIKARI_SERVER_COUNT":  "2",
		"SHIKARI_CLIENT_COUNT":  "1",
		"SHIKARI_LAUNCH_MODE":   "create",
		"SHIKARI_VM_MODE":       "client",
		"SHIKARI_VM_GROUP":      "client",
		"CONSUL_LICENSE":        "a 'quoted' license",
	}
	if !reflect.DeepEqual(env, want) {
		t.Errorf("murphy-cli-01 env = %v, want %v", env, want)
	}

	if mode := injectedEnv(t, calls, "murphy-srv-02")["SHIKARI_VM_MODE"]; mode != "server" {
		t.Errorf("murphy-srv-02 SHIKARI_VM_MODE = %q, want server", mode)
	}
}

func TestCreateClusterReportsFailedVMs(t *testing.T) {
	fake := limatest.Install(t)
	fake.FailOn("murphy-srv-02")

	c := ShikariCluster{Name: "murphy", Arch: "aarch64", NumServers: 2, Template: "hashibox"}
	err := c.CreateCluster(false)
	if err == nil || !strings.Contains(err.Error(), "murphy-srv-02") {
		t.Fatalf("CreateCluster = %v, want the failed VM", err)
	}
	if strings.Contains(err.Error(), "murphy-srv-01") {
		t.Errorf("CreateCluster = %v, murphy-srv-01 did not fail", err)
	}
}

func TestScaleUpFillsGaps(t *testing.T) {
	fake := limatest.Install(t,
		instance("murphy-srv-01", "Running"),
		instance("murphy-srv-03", "Running"),
		instance("murphy-cli-01", "Running"),
	)

	c := ShikariCluster{Name: "murphy", Arch: "aarch64", NumServers: 3, ServersSet: true, Template: "hashibox"}
	if err := c.CreateCluster(true); err != nil {
		t.Fatalf("CreateCluster(scale) = %v", err)
	}

	calls := fake.Calls()
	if got, want := startedVMs(calls), []string{"murphy-srv-02"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("started %v, want %v", got, want)
	}

	env := injectedEnv(t, calls, "murphy-srv-02")
	if env["SHIKARI_SERVER_COUNT"] != "3" || env["SHIKARI_CLIENT_COUNT"] != "1" || env["SHIKARI_LAUNCH_MODE"] != "scale" {
		t.Errorf("murphy-srv-02 env = %v, want 3 servers, 1 client, scale", env)
	}
}

func TestScaleDown(t *testing.T) {
	existing := []string{
		instance("murphy-srv-01", "Running"),
		instance("murphy-srv-02", "Running"),
		instance("murphy-srv-03", "Running"),
	}

	t.Run("refused without force", func(t *testing.T) {
		fake := limatest.Install(t, existing...)

		c := ShikariCluster{Name: "murphy", NumServers: 1, ServersSet: true, Template: "hashibox"}
		err := c.CreateCluster(true)
		if err == nil || !strings.Contains(err.Error(), "murphy-srv-03,murphy-srv-02") {
			t.Errorf("CreateCluster(scale) = %v, want the VMs that would be destroyed", err)
		}
		if calls := fake.Calls(); len(calls) != 0 {
			t.Errorf("limactl was called: %v", calls)
		}
	})

	t.Run("forced", func(t *testing.T) {
		fake := limatest.Install(t, existing...)

		c := ShikariCluster{Name: "murphy", NumServers: 1, ServersSet: true, Template: "hashibox", Force: true}
		if err := c.CreateCluster(true); err != nil {
			t.Fatalf("CreateCluster(scale) = %v", err)
		}

		want := [][]string{{"delete", "-f", "murphy-srv-02"}, {"delete", "-f", "murphy-srv-03"}}
		if got := fake.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("limactl calls = %v, want %v", got, want)
		}
	})
}

func TestCreateClusterImageSetsLocationAndArch(t *testing.T) {
	fake := limatest.Install(t)

	imgFile := filepath.Join(t.TempDir(), "custom.qcow2")
	if err := os.WriteFile(imgFile, []byte("img"), 0o644); err != nil {
		t.Fatal(err)
	}

	c := ShikariCluster{Name: "murphy", Arch: "aarch64", NumServers: 1, Template: "hashibox", ImgPath: imgFile}
	if err := c.CreateCluster(false); err != nil {
		t.Fatalf("CreateCluster = %v", err)
	}

	calls := fake.Calls()
	if len(calls) != 1 {
		t.Fatalf("calls = %v, want 1", calls)
	}

	var expr string
	for i, arg := range calls[0] {
		if arg == "--set" && i+1 < len(calls[0]) {
			expr = calls[0][i+1]
		}
	}

	got := assignments(t, expr)
	if got[".images[0].location"] != imgFile {
		t.Errorf(".images[0].location = %q, want %q", got[".images[0].location"], imgFile)
	}
	if got[".images[0].arch"] != "aarch64" {
		t.Errorf(".images[0].arch = %q, want aarch64", got[".images[0].arch"])
	}
}

func TestCreateClusterResourceAndNetworkOverrides(t *testing.T) {
	fake := limatest.Install(t)

	c := ShikariCluster{
		Name:         "murphy",
		Arch:         "aarch64",
		NumServers:   1,
		NumClients:   1,
		Template:     "hashibox",
		CPUs:         2,
		ClientCPUs:   4,
		Memory:       "2GiB",
		ServerMemory: "4GiB",
		Disk:         "40GiB",
		Network:      "lima:user-v2",
	}

	if err := c.CreateCluster(false); err != nil {
		t.Fatalf("CreateCluster = %v", err)
	}

	exprFor := func(vmName string) string {
		for _, call := range fake.Calls() {
			if len(call) > 2 && call[0] == "start" && call[2] == vmName {
				for i, arg := range call {
					if arg == "--set" && i+1 < len(call) {
						return call[i+1]
					}
				}
			}
		}
		return ""
	}

	srvExpr := exprFor("murphy-srv-01")
	if !strings.Contains(srvExpr, ".cpus = 2") {
		t.Errorf("srv expr = %q, want .cpus = 2", srvExpr)
	}
	srvVals := assignments(t, srvExpr)
	if srvVals[".memory"] != "4GiB" || srvVals[".disk"] != "40GiB" || srvVals[".networks[0].lima"] != "user-v2" {
		t.Errorf("srv assignments = %v", srvVals)
	}

	cliExpr := exprFor("murphy-cli-01")
	if !strings.Contains(cliExpr, ".cpus = 4") {
		t.Errorf("cli expr = %q, want .cpus = 4", cliExpr)
	}
	cliVals := assignments(t, cliExpr)
	if cliVals[".memory"] != "2GiB" || cliVals[".disk"] != "40GiB" {
		t.Errorf("cli assignments = %v", cliVals)
	}
}

func TestCreateClusterResourceValidation(t *testing.T) {
	limatest.Install(t)

	tests := []ShikariCluster{
		{Name: "murphy", NumServers: 1, Template: "hashibox", CPUs: -1},
		{Name: "murphy", NumServers: 1, Template: "hashibox", Memory: "four"},
		{Name: "murphy", NumServers: 1, Template: "hashibox", ClientDisk: "big"},
		{Name: "murphy", NumServers: 1, Template: "hashibox", Network: "lima:"},
	}

	for _, c := range tests {
		if err := c.CreateCluster(false); err == nil {
			t.Errorf("CreateCluster(%+v) succeeded, want validation error", c)
		}
	}
}

func TestCreateClusterOrderedSkipsClientsOnServerFailure(t *testing.T) {
	fake := limatest.Install(t)
	fake.FailOn("murphy-srv-01")

	c := ShikariCluster{
		Name:       "murphy",
		Arch:       "aarch64",
		NumServers: 1,
		NumClients: 2,
		Template:   "hashibox",
		Ordered:    true,
	}

	if err := c.CreateCluster(false); err == nil {
		t.Fatal("CreateCluster succeeded, want server failure")
	}

	if got := startedVMs(fake.Calls()); !reflect.DeepEqual(got, []string{"murphy-srv-01"}) {
		t.Errorf("started %v, want only murphy-srv-01 (clients must not start)", got)
	}
}

func TestCreateClusterOrderedInjectsServerIPs(t *testing.T) {
	dir := t.TempDir()
	script := `#!/bin/sh
dir=$(dirname "$0")
line=""
for arg in "$@"; do line="$line$arg$(printf '\037')"; done
printf '%s\n' "$line" >> "$dir/calls"
case "$1" in
list) ;;
shell)
  case "$2" in
  murphy-srv-01) echo '[{"ifname":"lima0","addr_info":[{"family":"inet","local":"192.168.105.10"}]}]' ;;
  murphy-srv-02) echo '[{"ifname":"lima0","addr_info":[{"family":"inet","local":"192.168.105.11"}]}]' ;;
  esac
  ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "limactl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	c := ShikariCluster{
		Name:       "murphy",
		Arch:       "aarch64",
		NumServers: 2,
		NumClients: 1,
		Template:   "hashibox",
		Ordered:    true,
	}

	if err := c.CreateCluster(false); err != nil {
		t.Fatalf("CreateCluster(ordered) = %v", err)
	}

	raw, err := os.ReadFile(filepath.Join(dir, "calls"))
	if err != nil {
		t.Fatal(err)
	}

	var calls [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		calls = append(calls, strings.Split(strings.TrimSuffix(line, "\x1f"), "\x1f"))
	}

	env := injectedEnv(t, calls, "murphy-cli-01")
	if env["SHIKARI_SERVER_IPS"] != "192.168.105.10,192.168.105.11" {
		t.Errorf("SHIKARI_SERVER_IPS = %q, want 192.168.105.10,192.168.105.11", env["SHIKARI_SERVER_IPS"])
	}
}

func TestCreateClusterRollbackDeletesSucceededVMs(t *testing.T) {
	fake := limatest.Install(t)
	fake.FailOn("murphy-srv-02")

	c := ShikariCluster{
		Name:       "murphy",
		Arch:       "aarch64",
		NumServers: 2,
		Template:   "hashibox",
		Rollback:   true,
	}

	err := c.CreateCluster(false)
	if err == nil || !strings.Contains(err.Error(), "murphy-srv-02") {
		t.Fatalf("CreateCluster(rollback) = %v, want murphy-srv-02 error", err)
	}

	var deleted []string
	for _, call := range fake.Calls() {
		if len(call) == 3 && call[0] == "delete" && call[1] == "-f" {
			deleted = append(deleted, call[2])
		}
	}
	if !reflect.DeepEqual(deleted, []string{"murphy-srv-01"}) {
		t.Errorf("rolled back %v, want [murphy-srv-01]", deleted)
	}
}

func TestScaleDownPreDestroyHook(t *testing.T) {
	existing := []string{
		instance("murphy-srv-01", "Running"),
		instance("murphy-srv-02", "Running"),
		instance("murphy-srv-03", "Running"),
	}

	t.Run("runs hook before deleting", func(t *testing.T) {
		fake := limatest.Install(t, existing...)

		c := ShikariCluster{
			Name:       "murphy",
			NumServers: 2,
			ServersSet: true,
			Template:   "hashibox",
			Force:      true,
			PreDestroy: "consul leave",
		}
		if err := c.CreateCluster(true); err != nil {
			t.Fatalf("CreateCluster(scale) = %v", err)
		}

		want := [][]string{
			{"delete", "-f", "murphy-srv-03"},
			{"shell", "murphy-srv-03", "sh", "-c", "consul leave"},
		}
		if got := fake.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %v, want %v", got, want)
		}
	})

	t.Run("skips delete when hook fails", func(t *testing.T) {
		fake := limatest.Install(t, existing...)
		fake.FailOn("murphy-srv-02")

		c := ShikariCluster{
			Name:       "murphy",
			NumServers: 1,
			ServersSet: true,
			Template:   "hashibox",
			Force:      true,
			PreDestroy: "consul leave",
		}
		err := c.CreateCluster(true)
		if err == nil || !strings.Contains(err.Error(), "pre-destroy hook failed on murphy-srv-02") {
			t.Fatalf("CreateCluster(scale) = %v, want pre-destroy failure on murphy-srv-02", err)
		}

		for _, call := range fake.Calls() {
			if len(call) == 3 && call[0] == "delete" && call[2] == "murphy-srv-02" {
				t.Errorf("murphy-srv-02 was deleted despite failed pre-destroy hook")
			}
		}
	})
}

func TestClusterMetadataRecordedAndInheritedOnScale(t *testing.T) {
	imgFile := filepath.Join(t.TempDir(), "custom.qcow2")
	if err := os.WriteFile(imgFile, []byte("img"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. Verify create records SHIKARI_IMAGE, SHIKARI_NETWORK, SHIKARI_CPUS/MEMORY/DISK, SHIKARI_USER_ENV_KEYS
	fake := limatest.Install(t)
	c := ShikariCluster{
		Name:         "murphy",
		Arch:         "aarch64",
		NumServers:   1,
		Template:     "hashibox",
		ImgPath:      imgFile,
		Network:      "lima:shared",
		ServerCPUs:   3,
		ServerMemory: "6GiB",
		ServerDisk:   "80GiB",
		EnvVars:      []string{"CONSUL_DC=dc1", "CONSUL_LICENSE=secret", "FOO=bar"},
	}
	if err := c.CreateCluster(false); err != nil {
		t.Fatalf("CreateCluster = %v", err)
	}

	env := injectedEnv(t, fake.Calls(), "murphy-srv-01")
	if env["SHIKARI_IMAGE"] != imgFile ||
		env["SHIKARI_NETWORK"] != "lima:shared" ||
		env["SHIKARI_CPUS"] != "3" ||
		env["SHIKARI_MEMORY"] != "6GiB" ||
		env["SHIKARI_DISK"] != "80GiB" ||
		env["SHIKARI_USER_ENV_KEYS"] != "CONSUL_DC,FOO" {
		t.Errorf("recorded metadata env = %v", env)
	}

	// 2. Verify InheritFromCluster restores all recorded metadata unless overridden
	scaleReq := ShikariCluster{
		Name:    "murphy",
		EnvVars: []string{"FOO=override"},
	}
	existing := []lima.LimaVM{
		{
			Name: "murphy-srv-01",
			Arch: "aarch64",
			Config: lima.Config{Env: map[string]string{
				"SHIKARI_CLUSTER_NAME":  "murphy",
				"SHIKARI_TEMPLATE":      "template://hashibox",
				"SHIKARI_IMAGE":         imgFile,
				"SHIKARI_NETWORK":       "lima:shared",
				"SHIKARI_CPUS":          "3",
				"SHIKARI_MEMORY":        "6GiB",
				"SHIKARI_DISK":          "80GiB",
				"SHIKARI_USER_ENV_KEYS": "CONSUL_DC,FOO",
				"CONSUL_DC":             "dc1",
				"FOO":                   "bar",
			}},
		},
	}

	if warn := scaleReq.InheritFromCluster(existing, InheritFlags{}); warn != "" {
		t.Errorf("unexpected warning: %s", warn)
	}
	if scaleReq.ImgPath != imgFile || scaleReq.Network != "lima:shared" ||
		scaleReq.ServerCPUs != 3 || scaleReq.ServerMemory != "6GiB" || scaleReq.ServerDisk != "80GiB" {
		t.Errorf("inherited scaleReq = %+v", scaleReq)
	}
	wantEnv := []string{"FOO=override", "CONSUL_DC=dc1"}
	if !reflect.DeepEqual(scaleReq.EnvVars, wantEnv) {
		t.Errorf("inherited EnvVars = %v, want %v", scaleReq.EnvVars, wantEnv)
	}
}

func TestCreateAndScaleNamedNodeGroups(t *testing.T) {
	t.Run("create custom groups with per-group overrides", func(t *testing.T) {
		fake := limatest.Install(t)
		c := ShikariCluster{
			Name:       "murphy",
			Arch:       "aarch64",
			NumServers: 1,
			Template:   "hashibox",
			Groups: []NodeGroup{
				{
					Name:     "vault",
					Count:    2,
					Template: "vaultbox",
					CPUs:     4,
					Memory:   "4GiB",
					EnvVars:  []string{"VAULT_MODE=ha"},
				},
			},
		}
		if err := c.CreateCluster(false); err != nil {
			t.Fatalf("CreateCluster = %v", err)
		}

		calls := fake.Calls()
		wantVMs := []string{"murphy-srv-01", "murphy-vault-01", "murphy-vault-02"}
		if got := startedVMs(calls); !reflect.DeepEqual(got, wantVMs) {
			t.Fatalf("started = %v, want %v", got, wantVMs)
		}

		vaultEnv := injectedEnv(t, calls, "murphy-vault-01")
		if vaultEnv["SHIKARI_VM_GROUP"] != "vault" || vaultEnv["SHIKARI_TEMPLATE"] != "template://vaultbox" || vaultEnv["VAULT_MODE"] != "ha" {
			t.Errorf("vault env = %v", vaultEnv)
		}
	})

	t.Run("scale custom group down with force", func(t *testing.T) {
		fake := limatest.Install(t,
			instance("murphy-srv-01", "Running"),
			instance("murphy-vault-01", "Running"),
			instance("murphy-vault-02", "Running"),
		)
		c := ShikariCluster{
			Name:     "murphy",
			Arch:     "aarch64",
			Template: "hashibox",
			Force:    true,
			Groups:   []NodeGroup{{Name: "vault", Count: 1}},
		}
		if err := c.CreateCluster(true); err != nil {
			t.Fatalf("CreateCluster(scale) = %v", err)
		}

		want := [][]string{{"delete", "-f", "murphy-vault-02"}}
		if got := fake.Calls(); !reflect.DeepEqual(got, want) {
			t.Errorf("calls = %v, want %v", got, want)
		}
	})

	t.Run("rejects reserved group names", func(t *testing.T) {
		limatest.Install(t)
		c := ShikariCluster{
			Name:     "murphy",
			Template: "hashibox",
			Groups:   []NodeGroup{{Name: "srv", Count: 1}},
		}
		if err := c.CreateCluster(false); err == nil || !strings.Contains(err.Error(), "reserved") {
			t.Errorf("reserved group = %v, want reserved error", err)
		}
	})
}
