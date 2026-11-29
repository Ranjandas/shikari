package spec

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ranjandas/shikari/app/shikari"
	"gopkg.in/yaml.v3"
)

const DefaultFile = "shikari.yaml"

// RoleSpec defines count and optional resource overrides for servers or clients.
type RoleSpec struct {
	Count  int    `yaml:"count"`
	CPUs   int    `yaml:"cpus"`
	Memory string `yaml:"memory"`
	Disk   string `yaml:"disk"`
}

// ClusterSpec is the declarative schema for shikari.yaml.
type ClusterSpec struct {
	Name       string            `yaml:"name"`
	Arch       string            `yaml:"arch"`
	Scenario   string            `yaml:"scenario"`
	Template   string            `yaml:"template"`
	Image      string            `yaml:"image"`
	Network    string            `yaml:"network"`
	Ordered    bool              `yaml:"ordered"`
	Rollback   bool              `yaml:"rollback"`
	PreDestroy string            `yaml:"pre_destroy"`
	CPUs       int               `yaml:"cpus"`
	Memory     string            `yaml:"memory"`
	Disk       string            `yaml:"disk"`
	Servers    RoleSpec          `yaml:"servers"`
	Clients    RoleSpec          `yaml:"clients"`
	Env        map[string]string `yaml:"env"`
}

// Load reads, strictly decodes, and validates a shikari.yaml cluster manifest.
// Relative template and image file paths are resolved against the directory
// containing the manifest file.
func Load(path string) (ClusterSpec, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return ClusterSpec{}, fmt.Errorf("cannot resolve manifest path %s: %w", path, err)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return ClusterSpec{}, fmt.Errorf("failed to read cluster spec %s: %w", path, err)
	}

	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	var s ClusterSpec
	if err := dec.Decode(&s); err != nil {
		return ClusterSpec{}, fmt.Errorf("invalid cluster spec %s: %w", path, err)
	}

	if err := s.validate(); err != nil {
		return ClusterSpec{}, fmt.Errorf("invalid cluster spec %s: %w", path, err)
	}

	baseDir := filepath.Dir(absPath)
	if s.Template != "" && !strings.Contains(s.Template, "://") {
		lower := strings.ToLower(s.Template)
		if (strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml")) && !filepath.IsAbs(s.Template) {
			s.Template = filepath.Join(baseDir, s.Template)
		}
	}
	if s.Image != "" && !filepath.IsAbs(s.Image) {
		s.Image = filepath.Join(baseDir, s.Image)
	}

	return s, nil
}

func (s ClusterSpec) validate() error {
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if s.Scenario != "" && s.Template != "" {
		return fmt.Errorf("scenario and template cannot both be set")
	}
	if s.Servers.Count < 0 || s.Servers.Count > 255 {
		return fmt.Errorf("servers.count must be between 0 and 255, got %d", s.Servers.Count)
	}
	if s.Clients.Count < 0 || s.Clients.Count > 255 {
		return fmt.Errorf("clients.count must be between 0 and 255, got %d", s.Clients.Count)
	}
	if s.Servers.Count == 0 && s.Clients.Count == 0 {
		return fmt.Errorf("at least one server or client is required")
	}
	return nil
}

// ToCluster converts a ClusterSpec into a ShikariCluster ready for create/scale.
func (s ClusterSpec) ToCluster(defaultArch string) shikari.ShikariCluster {
	arch := s.Arch
	if arch == "" {
		arch = defaultArch
	}
	tmpl := s.Template
	if tmpl == "" {
		tmpl = "./hashibox.yaml"
	}

	keys := make([]string, 0, len(s.Env))
	for k := range s.Env {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	envVars := make([]string, 0, len(keys))
	for _, k := range keys {
		envVars = append(envVars, k+"="+s.Env[k])
	}

	return shikari.ShikariCluster{
		Name:         s.Name,
		Arch:         arch,
		NumServers:   uint8(s.Servers.Count),
		NumClients:   uint8(s.Clients.Count),
		ServersSet:   true,
		ClientsSet:   true,
		Template:     tmpl,
		EnvVars:      envVars,
		ImgPath:      s.Image,
		CPUs:         s.CPUs,
		ServerCPUs:   s.Servers.CPUs,
		ClientCPUs:   s.Clients.CPUs,
		Memory:       s.Memory,
		ServerMemory: s.Servers.Memory,
		ClientMemory: s.Clients.Memory,
		Disk:         s.Disk,
		ServerDisk:   s.Servers.Disk,
		ClientDisk:   s.Clients.Disk,
		Network:      s.Network,
		Ordered:      s.Ordered,
		Rollback:     s.Rollback,
		PreDestroy:   s.PreDestroy,
	}
}
