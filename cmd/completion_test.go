package cmd

import (
	"reflect"
	"testing"

	"github.com/ranjandas/shikari/internal/limatest"
	"github.com/spf13/cobra"
)

func TestCompleteClusterNames(t *testing.T) {
	limatest.Install(t,
		`{"name":"beta-srv-01","status":"Running","config":{"env":{"SHIKARI_CLUSTER_NAME":"beta"}}}`,
		`{"name":"alpha-srv-01","status":"Running","config":{"env":{"SHIKARI_CLUSTER_NAME":"alpha"}}}`,
		`{"name":"alpha-cli-01","status":"Stopped","config":{"env":{"SHIKARI_CLUSTER_NAME":"alpha"}}}`,
		`{"name":"unrelated","status":"Running"}`,
	)

	got, dir := completeClusterNames(nil, nil, "")
	if dir != cobra.ShellCompDirectiveNoFileComp {
		t.Errorf("directive = %v, want NoFileComp", dir)
	}
	want := []string{"alpha", "beta"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("clusters = %v, want %v", got, want)
	}

	got, _ = completeClusterNames(nil, nil, "al")
	if !reflect.DeepEqual(got, []string{"alpha"}) {
		t.Errorf("filtered clusters = %v, want [alpha]", got)
	}
}

func TestCompleteClusterInstances(t *testing.T) {
	limatest.Install(t,
		`{"name":"murphy-srv-02","status":"Running","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
		`{"name":"murphy-srv-01","status":"Running","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
		`{"name":"murphy-cli-01","status":"Running","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
	)

	c := newExecCmd()
	_ = c.Flags().Set("name", "murphy")

	allFn := completeClusterInstances(false)
	got, _ := allFn(c, nil, "")
	want := []string{"cli-01", "srv-01", "srv-02"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("all instances = %v, want %v", got, want)
	}

	srvFn := completeClusterInstances(true)
	got, _ = srvFn(c, nil, "srv")
	want = []string{"srv-01", "srv-02"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("server instances = %v, want %v", got, want)
	}
}

func TestCompleteRunningVMs(t *testing.T) {
	limatest.Install(t,
		`{"name":"murphy-srv-01","status":"Running"}`,
		`{"name":"murphy-srv-02","status":"Stopped"}`,
		`{"name":"murphy-cli-01","status":"Running"}`,
	)

	got, _ := completeRunningVMs(nil, nil, "murphy-")
	want := []string{"murphy-cli-01", "murphy-srv-01"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("running VMs = %v, want %v", got, want)
	}

	got, _ = completeRunningVMs(nil, []string{"murphy-srv-01"}, "")
	if len(got) != 0 {
		t.Errorf("second arg completions = %v, want empty", got)
	}
}

func TestCompleteEnvProducts(t *testing.T) {
	got, _ := completeEnvProducts(nil, nil, "co")
	if !reflect.DeepEqual(got, []string{"consul"}) {
		t.Errorf("single product = %v, want [consul]", got)
	}

	got, _ = completeEnvProducts(nil, nil, "consul,n")
	if !reflect.DeepEqual(got, []string{"consul,nomad"}) {
		t.Errorf("comma product = %v, want [consul,nomad]", got)
	}

	got, _ = completeEnvProducts(nil, nil, "consul,")
	want := []string{"consul,nomad", "consul,vault", "consul,boundary", "consul,k3s"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("comma remaining = %v, want %v", got, want)
	}
}

func TestCompleteListOutput(t *testing.T) {
	got, _ := completeListOutput(nil, nil, "j")
	if !reflect.DeepEqual(got, []string{"json"}) {
		t.Errorf("output completion = %v, want [json]", got)
	}
}
