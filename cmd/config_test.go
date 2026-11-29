package cmd

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

func TestRootConfigLoading(t *testing.T) {
	t.Cleanup(func() {
		configFile = ""
		lima.SetConfigParallelism(lima.DefaultParallelism)
	})
	t.Setenv("SHIKARI_PARALLELISM", "")
	t.Setenv("SHIKARI_CONFIG", "")

	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("parallelism: 5\nscenarios:\n  repo: acme/scenarios\n  ref: v2\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	configFile = cfgPath
	dummy := &cobra.Command{Use: "dummy"}
	dummy.SetContext(context.Background())

	if err := rootCmd.PersistentPreRunE(dummy, nil); err != nil {
		t.Fatalf("PersistentPreRunE = %v", err)
	}

	cfg := configFromCmd(dummy)
	if cfg.Parallelism != 5 || cfg.Scenarios.Repo != "acme/scenarios" || cfg.Scenarios.Ref != "v2" {
		t.Errorf("configFromCmd = %+v", cfg)
	}
	if got := lima.Parallelism(); got != 5 {
		t.Errorf("lima.Parallelism() = %d, want 5", got)
	}
}
