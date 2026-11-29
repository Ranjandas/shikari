package cmd

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ranjandas/shikari/internal/limatest"
)

func createLocalGitScenarioRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	tmpl := filepath.Join(repo, "scenarios", "nomad-demo", "hashibox.yaml")
	if err := os.MkdirAll(filepath.Dir(tmpl), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tmpl, []byte("cpus: 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, args := range [][]string{
		{"init", "-b", "main"},
		{"config", "user.name", "Test"},
		{"config", "user.email", "test@example.com"},
		{"add", "."},
		{"commit", "-m", "init"},
	} {
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return repo
}

func TestScenarioCLIAndCreateIntegration(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	repo := createLocalGitScenarioRepo(t)
	t.Setenv("SHIKARI_SCENARIOS_REPO", repo)
	t.Setenv("SHIKARI_SCENARIOS_REF", "main")

	// 1. scenario list remote
	var out bytes.Buffer
	c := newScenarioCmd()
	c.SetOut(&out)
	c.SetArgs([]string{"list"})
	if err := c.Execute(); err != nil {
		t.Fatalf("scenario list = %v", err)
	}
	if !strings.Contains(out.String(), "nomad-demo") {
		t.Errorf("list output = %q, want nomad-demo", out.String())
	}

	// 2. scenario pull
	out.Reset()
	c = newScenarioCmd()
	c.SetOut(&out)
	c.SetArgs([]string{"pull", "nomad-demo"})
	if err := c.Execute(); err != nil {
		t.Fatalf("scenario pull = %v", err)
	}
	if !strings.Contains(out.String(), "hashibox.yaml") {
		t.Errorf("pull output = %q", out.String())
	}

	// 3. scenario path
	out.Reset()
	c = newScenarioCmd()
	c.SetOut(&out)
	c.SetArgs([]string{"path", "nomad-demo"})
	if err := c.Execute(); err != nil {
		t.Fatalf("scenario path = %v", err)
	}
	expectedPath := filepath.Join(home, ".shikari", "scenarios", "nomad-demo", "hashibox.yaml")
	if strings.TrimSpace(out.String()) != expectedPath {
		t.Errorf("path = %q, want %q", strings.TrimSpace(out.String()), expectedPath)
	}

	// 4. create --scenario uses pulled template
	fake := limatest.Install(t)
	create := newCreateCmd()
	create.SetArgs([]string{"-n", "murphy", "-s", "1", "--scenario", "nomad-demo"})
	if err := create.Execute(); err != nil {
		t.Fatalf("create --scenario = %v", err)
	}
	calls := fake.Calls()
	if len(calls) != 1 || !strings.Contains(strings.Join(calls[0], " "), expectedPath) {
		t.Errorf("create calls = %v, want template %s", calls, expectedPath)
	}
}
