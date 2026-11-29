package scenario

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNormalizeRepoURL(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"Ranjandas/shikari-scenarios", "https://github.com/Ranjandas/shikari-scenarios.git"},
		{"https://git.corp.example.com/team/scenarios.git", "https://git.corp.example.com/team/scenarios.git"},
		{"git@github.corp.example.com:team/scenarios.git", "git@github.corp.example.com:team/scenarios.git"},
		{"/tmp/local-scenarios", "/tmp/local-scenarios"},
	}

	for _, tt := range tests {
		if got := NormalizeRepoURL(tt.in); got != tt.want {
			t.Errorf("NormalizeRepoURL(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestParseSpec(t *testing.T) {
	name, ref, err := ParseSpec("nomad-consul@v1.0.0")
	if err != nil || name != "nomad-consul" || ref != "v1.0.0" {
		t.Errorf("ParseSpec = %q, %q, %v", name, ref, err)
	}

	name, ref, err = ParseSpec("k3s")
	if err != nil || name != "k3s" || ref != "" {
		t.Errorf("ParseSpec(k3s) = %q, %q, %v", name, ref, err)
	}

	for _, bad := range []string{"", "../evil", "a/b", "@main"} {
		if _, _, err := ParseSpec(bad); err == nil {
			t.Errorf("ParseSpec(%q) succeeded, want error", bad)
		}
	}
}

func createTestScenarioRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()

	files := map[string]string{
		"scenarios/nomad-consul/hashibox.yaml":   "cpus: 2\n",
		"scenarios/nomad-consul/setup.sh":        "#!/bin/sh\necho hi\n",
		"scenarios/k3s-cluster/k3s-cluster.yaml": "cpus: 2\n",
		"packer/README.md":                       "not a scenario\n",
	}
	for rel, content := range files {
		full := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	runGit := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
	}

	runGit("init", "-b", "main")
	runGit("config", "user.name", "Test")
	runGit("config", "user.email", "test@example.com")
	runGit("add", ".")
	runGit("commit", "-m", "initial")
	runGit("tag", "v1.0.0")

	return repo
}

func TestListRemotePullAndResolveLocal(t *testing.T) {
	repo := createTestScenarioRepo(t)
	storeDir := filepath.Join(t.TempDir(), "scenarios")

	remote, err := ListRemote(context.Background(), repo, "main")
	if err != nil {
		t.Fatalf("ListRemote = %v", err)
	}
	if len(remote) != 2 || remote[0].Name != "k3s-cluster" || remote[1].Name != "nomad-consul" {
		t.Fatalf("ListRemote = %+v", remote)
	}

	pulled, err := Pull(context.Background(), storeDir, repo, "nomad-consul", "v1.0.0", true, false)
	if err != nil {
		t.Fatalf("Pull = %v", err)
	}
	if pulled.Name != "nomad-consul@v1.0.0" || pulled.TemplateFile != "hashibox.yaml" {
		t.Errorf("pulled = %+v", pulled)
	}
	if _, err := os.Stat(filepath.Join(storeDir, "nomad-consul@v1.0.0", "setup.sh")); err != nil {
		t.Errorf("supporting script not copied: %v", err)
	}

	// Pulling again without --force fails
	if _, err := Pull(context.Background(), storeDir, repo, "nomad-consul", "v1.0.0", true, false); err == nil {
		t.Error("duplicate Pull without force succeeded, want error")
	}

	// Pulling with --force succeeds
	if _, err := Pull(context.Background(), storeDir, repo, "nomad-consul", "v1.0.0", true, true); err != nil {
		t.Fatalf("Pull(force) = %v", err)
	}

	local, err := ListLocal(storeDir)
	if err != nil || len(local) != 1 || local[0].Name != "nomad-consul@v1.0.0" {
		t.Errorf("ListLocal = %+v, %v", local, err)
	}

	resolved, err := ResolveLocal(storeDir, "nomad-consul@v1.0.0")
	if err != nil || !strings.HasSuffix(resolved.TemplatePath, filepath.Join("nomad-consul@v1.0.0", "hashibox.yaml")) {
		t.Errorf("ResolveLocal = %+v, %v", resolved, err)
	}
}
