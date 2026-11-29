package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	DefaultParallelism   = 3
	DefaultScenariosRepo = "Ranjandas/shikari-scenarios"
	DefaultScenariosRef  = "main"
)

// ScenariosConfig configures where `shikari scenario` fetches scenarios from.
type ScenariosConfig struct {
	Repo string `yaml:"repo"`
	Ref  string `yaml:"ref"`
}

// Config holds user-level defaults loaded from ~/.shikari/config.yaml.
type Config struct {
	Parallelism int
	Scenarios   ScenariosConfig
}

type rawConfig struct {
	Parallelism *int             `yaml:"parallelism"`
	Scenarios   *ScenariosConfig `yaml:"scenarios"`
}

// Default returns the built-in default configuration.
func Default() Config {
	return Config{
		Parallelism: DefaultParallelism,
		Scenarios: ScenariosConfig{
			Repo: DefaultScenariosRepo,
			Ref:  DefaultScenariosRef,
		},
	}
}

// ResolvePath returns the config file path to load and whether it was
// explicitly requested (via --config or SHIKARI_CONFIG).
func ResolvePath(flagPath string) (string, bool, error) {
	if flagPath != "" {
		return flagPath, true, nil
	}
	if envPath := os.Getenv("SHIKARI_CONFIG"); envPath != "" {
		return envPath, true, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", false, err
	}
	return filepath.Join(home, ".shikari", "config.yaml"), false, nil
}

// Load reads user configuration with precedence:
// env vars > config file (--config > SHIKARI_CONFIG > ~/.shikari/config.yaml) > built-in defaults.
func Load(flagPath string) (Config, error) {
	cfg := Default()

	path, explicit, err := ResolvePath(flagPath)
	if err != nil {
		return Config{}, fmt.Errorf("failed to locate config file: %w", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) && !explicit {
			applyEnv(&cfg)
			return cfg, nil
		}
		return Config{}, fmt.Errorf("failed to read config file %s: %w", path, err)
	}

	if err := decodeStrict(data, &cfg, path); err != nil {
		return Config{}, err
	}

	applyEnv(&cfg)
	return cfg, nil
}

func decodeStrict(data []byte, cfg *Config, path string) error {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil
	}

	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	var raw rawConfig
	if err := dec.Decode(&raw); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return fmt.Errorf("invalid config file %s: %w", path, err)
	}

	if raw.Parallelism != nil {
		if *raw.Parallelism < 1 {
			return fmt.Errorf("invalid config file %s: parallelism must be at least 1, got %d", path, *raw.Parallelism)
		}
		cfg.Parallelism = *raw.Parallelism
	}

	if raw.Scenarios != nil {
		if repo := strings.TrimSpace(raw.Scenarios.Repo); repo != "" {
			cfg.Scenarios.Repo = repo
		}
		if ref := strings.TrimSpace(raw.Scenarios.Ref); ref != "" {
			cfg.Scenarios.Ref = ref
		}
	}

	return nil
}

func applyEnv(cfg *Config) {
	if value := os.Getenv("SHIKARI_PARALLELISM"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 {
			fmt.Fprintf(os.Stderr, "ignoring SHIKARI_PARALLELISM=%q, it must be a number above 0\n", value)
		} else {
			cfg.Parallelism = n
		}
	}

	if repo := strings.TrimSpace(os.Getenv("SHIKARI_SCENARIOS_REPO")); repo != "" {
		cfg.Scenarios.Repo = repo
	}

	if ref := strings.TrimSpace(os.Getenv("SHIKARI_SCENARIOS_REF")); ref != "" {
		cfg.Scenarios.Ref = ref
	}
}
