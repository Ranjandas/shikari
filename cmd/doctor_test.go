package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseLimaVersion(t *testing.T) {
	tests := []struct {
		input   string
		want    semver
		atLeast bool
		wantErr bool
	}{
		{"limactl version 0.16.0\n", semver{0, 16, 0}, false, false},
		{"limactl version 0.17.0\n", semver{0, 17, 0}, true, false},
		{"limactl version 1.0.4\n", semver{1, 0, 4}, true, false},
		{"limactl version 2.1.0-beta.1\n", semver{2, 1, 0}, true, false},
		{"unknown output", semver{}, false, true},
	}

	for _, tt := range tests {
		got, err := parseLimaVersion(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("parseLimaVersion(%q) err = %v, wantErr %v", tt.input, err, tt.wantErr)
			continue
		}
		if tt.wantErr {
			continue
		}
		if got != tt.want {
			t.Errorf("parseLimaVersion(%q) = %v, want %v", tt.input, got, tt.want)
		}
		if got.atLeast(minLimaVersion) != tt.atLeast {
			t.Errorf("%v.atLeast(%v) = %v, want %v", got, minLimaVersion, got.atLeast(minLimaVersion), tt.atLeast)
		}
	}
}

func installFakeLimaForDoctor(t *testing.T, version string, instances string) {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\ncase \"$1\" in\n--version) echo " + version + " ;;\nlist) cat <<'EOF'\n" + instances + "\nEOF\n;;\nesac\n"
	if err := os.WriteFile(filepath.Join(dir, "limactl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestRunDoctorJSON(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, ".shikari"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".shikari", "consul.hclic"), []byte("lic"), 0o600); err != nil {
		t.Fatal(err)
	}

	installFakeLimaForDoctor(t, `"limactl version 2.1.0"`,
		`{"name":"murphy-srv-01","status":"Running","config":{"env":{"SHIKARI_CLUSTER_NAME":"murphy"}}}`,
	)

	var out bytes.Buffer
	if err := runDoctor(&out, "json"); err != nil {
		t.Fatalf("runDoctor = %v", err)
	}

	var checks []doctorCheck
	if err := json.Unmarshal(out.Bytes(), &checks); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}

	byName := map[string]doctorCheck{}
	for _, c := range checks {
		byName[c.Name] = c
	}

	if byName["limactl"].Status != "ok" || !strings.Contains(byName["limactl"].Detail, "v2.1.0") {
		t.Errorf("limactl check = %+v", byName["limactl"])
	}
	if byName["licenses"].Status != "ok" || !strings.Contains(byName["licenses"].Detail, "CONSUL_LICENSE") {
		t.Errorf("licenses check = %+v", byName["licenses"])
	}
	if byName["clusters"].Status != "ok" || !strings.Contains(byName["clusters"].Detail, "1 cluster(s), 1 VM(s) (1 running)") {
		t.Errorf("clusters check = %+v", byName["clusters"])
	}
}

func TestRunDoctorFailsOnOldLima(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	installFakeLimaForDoctor(t, `"limactl version 0.16.0"`, "")

	var out bytes.Buffer
	err := runDoctor(&out, "table")
	if err == nil || !strings.Contains(err.Error(), "limactl") {
		t.Errorf("runDoctor(old lima) = %v, want limactl failure", err)
	}
	if !strings.Contains(out.String(), "fail") {
		t.Errorf("table output = %q, want fail row", out.String())
	}
}
