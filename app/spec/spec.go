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

// GroupSpec defines a named node group in shikari.yaml beyond servers/clients.
type GroupSpec struct {
	Count    int               `yaml:"count"`
	Template string            `yaml:"template"`
	Image    string            `yaml:"image"`
	Arch     string            `yaml:"arch"`
	CPUs     int               `yaml:"cpus"`
	Memory   string            `yaml:"memory"`
	Disk     string            `yaml:"disk"`
	Env      map[string]string `yaml:"env"`
}

// ClusterSpec is the declarative schema for shikari.yaml.
type ClusterSpec struct {
	Name       string               `yaml:"name"`
	Arch       string               `yaml:"arch"`
	Scenario   string               `yaml:"scenario"`
	Template   string               `yaml:"template"`
	Image      string               `yaml:"image"`
	Network    string               `yaml:"network"`
	Ordered    bool                 `yaml:"ordered"`
	Rollback   bool                 `yaml:"rollback"`
	PreDestroy string               `yaml:"pre_destroy"`
	CPUs       int                  `yaml:"cpus"`
	Memory     string               `yaml:"memory"`
	Disk       string               `yaml:"disk"`
	Servers    RoleSpec             `yaml:"servers"`
	Clients    RoleSpec             `yaml:"clients"`
	Groups     map[string]GroupSpec `yaml:"groups"`
	Env        map[string]string    `yaml:"env"`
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
	s.Template = resolveRelativeTemplate(baseDir, s.Template)
	if s.Image != "" && !filepath.IsAbs(s.Image) {
		s.Image = filepath.Join(baseDir, s.Image)
	}
	for name, g := range s.Groups {
		g.Template = resolveRelativeTemplate(baseDir, g.Template)
		if g.Image != "" && !filepath.IsAbs(g.Image) {
			g.Image = filepath.Join(baseDir, g.Image)
		}
		s.Groups[name] = g
	}

	return s, nil
}

func resolveRelativeTemplate(baseDir, tmpl string) string {
	if tmpl == "" || strings.Contains(tmpl, "://") || filepath.IsAbs(tmpl) {
		return tmpl
	}
	lower := strings.ToLower(tmpl)
	if strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml") {
		return filepath.Join(baseDir, tmpl)
	}
	return tmpl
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
	totalGroupNodes := 0
	for name, g := range s.Groups {
		if g.Count < 0 || g.Count > 255 {
			return fmt.Errorf("groups.%s.count must be between 0 and 255, got %d", name, g.Count)
		}
		totalGroupNodes += g.Count
	}
	if s.Servers.Count == 0 && s.Clients.Count == 0 && totalGroupNodes == 0 {
		return fmt.Errorf("at least one server, client, or group node is required")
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

	envVars := mapToEnvSlice(s.Env)

	groupNames := make([]string, 0, len(s.Groups))
	for name := range s.Groups {
		groupNames = append(groupNames, name)
	}
	sort.Strings(groupNames)

	groups := make([]shikari.NodeGroup, 0, len(groupNames))
	for _, name := range groupNames {
		g := s.Groups[name]
		groups = append(groups, shikari.NodeGroup{
			Name:     name,
			Count:    uint8(g.Count),
			Template: g.Template,
			Image:    g.Image,
			Arch:     g.Arch,
			CPUs:     g.CPUs,
			Memory:   g.Memory,
			Disk:     g.Disk,
			EnvVars:  mapToEnvSlice(g.Env),
		})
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
		Groups:       groups,
	}
}

func mapToEnvSlice(m map[string]string) []string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, k+"="+m[k])
	}
	return out
}
