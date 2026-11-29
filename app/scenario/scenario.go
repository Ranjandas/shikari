package scenario

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const metadataFile = ".shikari-scenario.yaml"

// Scenario describes a discovered or locally cached scenario.
type Scenario struct {
	Name         string `yaml:"name" json:"name"`
	TemplateFile string `yaml:"template_file" json:"template_file"`
	TemplatePath string `yaml:"-" json:"template_path,omitempty"`
	SourcePath   string `yaml:"source_path,omitempty" json:"source_path,omitempty"`
	Repo         string `yaml:"repo,omitempty" json:"repo,omitempty"`
	Ref          string `yaml:"ref,omitempty" json:"ref,omitempty"`
	PulledAt     string `yaml:"pulled_at,omitempty" json:"pulled_at,omitempty"`
}

// ParseSpec splits "<name>[@<ref>]" into name and ref. If no "@<ref>" suffix
// is present, ref is empty.
func ParseSpec(spec string) (name string, ref string, err error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return "", "", fmt.Errorf("scenario name cannot be empty")
	}

	name, ref, _ = strings.Cut(spec, "@")
	name = strings.TrimSpace(name)
	ref = strings.TrimSpace(ref)

	if name == "" || strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return "", "", fmt.Errorf("invalid scenario name %q", spec)
	}
	if strings.ContainsAny(ref, `/\`) || ref == ".." {
		return "", "", fmt.Errorf("invalid scenario ref %q", ref)
	}

	return name, ref, nil
}

// NormalizeRepoURL converts a GitHub "owner/repo" shorthand into an HTTPS clone
// URL while leaving full HTTPS, SSH, git://, file://, and local paths intact.
func NormalizeRepoURL(repo string) string {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return ""
	}
	if strings.Contains(repo, "://") || strings.HasPrefix(repo, "git@") ||
		strings.HasPrefix(repo, "/") || strings.HasPrefix(repo, "./") || strings.HasPrefix(repo, "../") {
		return repo
	}
	if _, err := os.Stat(repo); err == nil {
		return repo
	}
	if parts := strings.Split(repo, "/"); len(parts) == 2 && parts[0] != "" && parts[1] != "" {
		return fmt.Sprintf("https://github.com/%s.git", strings.TrimSuffix(repo, ".git"))
	}
	return repo
}

// StoreDir returns the local scenario cache directory (~/.shikari/scenarios).
func StoreDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".shikari", "scenarios"), nil
}

// CacheKey returns the directory name under StoreDir for a scenario.
func CacheKey(name, ref string) string {
	if ref == "" {
		return name
	}
	return name + "@" + ref
}

// Discover scans a checked-out scenario repository and returns all valid
// scenarios found. It checks a top-level "scenarios/" directory if present,
// otherwise the repository root.
//
// A subdirectory <name> is recognized as a scenario if it contains one of:
//  1. hashibox.yaml / hashibox.yml (shikari-scenarios convention)
//  2. <name>.yaml / <name>.yml
//  3. lima.yaml / lima.yml
//  4. a single *.yaml / *.yml file in that directory
func Discover(repoRoot string) ([]Scenario, error) {
	searchRoot := repoRoot
	relPrefix := ""
	if info, err := os.Stat(filepath.Join(repoRoot, "scenarios")); err == nil && info.IsDir() {
		searchRoot = filepath.Join(repoRoot, "scenarios")
		relPrefix = "scenarios"
	}

	entries, err := os.ReadDir(searchRoot)
	if err != nil {
		return nil, fmt.Errorf("failed to read scenarios directory %s: %w", searchRoot, err)
	}

	var found []Scenario
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		dirPath := filepath.Join(searchRoot, entry.Name())
		tmplFile := detectTemplateFile(dirPath, entry.Name())
		if tmplFile == "" {
			continue
		}

		srcPath := entry.Name()
		if relPrefix != "" {
			srcPath = filepath.ToSlash(filepath.Join(relPrefix, entry.Name()))
		}

		found = append(found, Scenario{
			Name:         entry.Name(),
			TemplateFile: tmplFile,
			TemplatePath: filepath.Join(dirPath, tmplFile),
			SourcePath:   srcPath,
		})
	}

	sort.Slice(found, func(i, j int) bool { return found[i].Name < found[j].Name })
	return found, nil
}

func detectTemplateFile(dir string, scenarioName string) string {
	preferred := []string{
		"hashibox.yaml",
		"hashibox.yml",
		scenarioName + ".yaml",
		scenarioName + ".yml",
		"lima.yaml",
		"lima.yml",
	}
	for _, candidate := range preferred {
		if info, err := os.Stat(filepath.Join(dir, candidate)); err == nil && !info.IsDir() {
			return candidate
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var yamlFiles []string
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		lower := strings.ToLower(e.Name())
		if strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml") {
			yamlFiles = append(yamlFiles, e.Name())
		}
	}
	if len(yamlFiles) == 1 {
		return yamlFiles[0]
	}
	return ""
}

// ListRemote clones the configured scenario repository at ref into a temporary
// directory and returns all discovered scenarios.
func ListRemote(ctx context.Context, repo, ref string) ([]Scenario, error) {
	tmpDir, err := os.MkdirTemp("", "shikari-scenarios-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	if err := cloneRepo(ctx, repo, ref, tmpDir); err != nil {
		return nil, err
	}

	scenarios, err := Discover(tmpDir)
	if err != nil {
		return nil, err
	}
	for i := range scenarios {
		scenarios[i].Repo = repo
		scenarios[i].Ref = ref
		scenarios[i].TemplatePath = ""
	}
	return scenarios, nil
}

// Pull fetches a single scenario from repo at ref and stores it under storeDir.
func Pull(ctx context.Context, storeDir, repo, name, ref string, pinRefInKey bool, force bool) (Scenario, error) {
	key := name
	if pinRefInKey {
		key = CacheKey(name, ref)
	}
	destDir := filepath.Join(storeDir, key)

	if _, err := os.Stat(destDir); err == nil {
		if !force {
			return Scenario{}, fmt.Errorf("scenario %q is already pulled at %s (pass --force to overwrite)", key, destDir)
		}
		if err := os.RemoveAll(destDir); err != nil {
			return Scenario{}, fmt.Errorf("failed to remove existing scenario %s: %w", destDir, err)
		}
	}

	tmpDir, err := os.MkdirTemp("", "shikari-scenarios-*")
	if err != nil {
		return Scenario{}, err
	}
	defer os.RemoveAll(tmpDir)

	if err := cloneRepo(ctx, repo, ref, tmpDir); err != nil {
		return Scenario{}, err
	}

	discovered, err := Discover(tmpDir)
	if err != nil {
		return Scenario{}, err
	}

	var matched *Scenario
	for i := range discovered {
		if discovered[i].Name == name {
			matched = &discovered[i]
			break
		}
	}
	if matched == nil {
		var available []string
		for _, s := range discovered {
			available = append(available, s.Name)
		}
		return Scenario{}, fmt.Errorf("scenario %q not found in %s (%s); available scenarios: %s", name, repo, ref, strings.Join(available, ", "))
	}

	srcDir := filepath.Dir(matched.TemplatePath)
	if err := os.MkdirAll(storeDir, 0o755); err != nil {
		return Scenario{}, err
	}
	if err := copyDir(srcDir, destDir); err != nil {
		_ = os.RemoveAll(destDir)
		return Scenario{}, fmt.Errorf("failed to copy scenario %s: %w", name, err)
	}

	result := Scenario{
		Name:         key,
		TemplateFile: matched.TemplateFile,
		TemplatePath: filepath.Join(destDir, matched.TemplateFile),
		SourcePath:   matched.SourcePath,
		Repo:         repo,
		Ref:          ref,
		PulledAt:     time.Now().UTC().Format(time.RFC3339),
	}

	metaBytes, err := yaml.Marshal(result)
	if err != nil {
		return Scenario{}, err
	}
	if err := os.WriteFile(filepath.Join(destDir, metadataFile), metaBytes, 0o644); err != nil {
		return Scenario{}, err
	}

	return result, nil
}

// ListLocal lists all scenarios cached in storeDir.
func ListLocal(storeDir string) ([]Scenario, error) {
	entries, err := os.ReadDir(storeDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Scenario{}, nil
		}
		return nil, err
	}

	var results []Scenario
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		dir := filepath.Join(storeDir, entry.Name())
		s, err := readLocalScenario(dir, entry.Name())
		if err != nil {
			continue
		}
		results = append(results, s)
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Name < results[j].Name })
	return results, nil
}

// ResolveLocal returns the cached scenario matching key, or os.ErrNotExist if
// not pulled yet.
func ResolveLocal(storeDir, key string) (Scenario, error) {
	dir := filepath.Join(storeDir, key)
	if _, err := os.Stat(dir); err != nil {
		return Scenario{}, err
	}
	return readLocalScenario(dir, key)
}

func readLocalScenario(dir, fallbackName string) (Scenario, error) {
	var s Scenario
	if data, err := os.ReadFile(filepath.Join(dir, metadataFile)); err == nil {
		if err := yaml.Unmarshal(data, &s); err == nil && s.TemplateFile != "" {
			if s.Name == "" {
				s.Name = fallbackName
			}
			s.TemplatePath = filepath.Join(dir, s.TemplateFile)
			return s, nil
		}
	}

	baseName, _, _ := strings.Cut(fallbackName, "@")
	tmpl := detectTemplateFile(dir, baseName)
	if tmpl == "" {
		return Scenario{}, fmt.Errorf("no Lima template found in %s", dir)
	}
	return Scenario{
		Name:         fallbackName,
		TemplateFile: tmpl,
		TemplatePath: filepath.Join(dir, tmpl),
	}, nil
}

func cloneRepo(ctx context.Context, repo, ref, destDir string) error {
	if ctx == nil {
		ctx = context.Background()
	}

	url := NormalizeRepoURL(repo)
	args := []string{"clone", "--depth", "1"}
	if ref != "" {
		args = append(args, "--branch", ref)
	}
	args = append(args, url, destDir)

	cmd := exec.CommandContext(ctx, "git", args...)
	if out, err := cmd.CombinedOutput(); err == nil {
		return nil
	} else if ref == "" {
		return fmt.Errorf("git clone %s failed: %w\n%s", url, err, strings.TrimSpace(string(out)))
	}

	// Fallback for commit SHAs (which `git clone --branch` does not accept).
	_ = os.RemoveAll(destDir)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	for _, gitArgs := range [][]string{
		{"-C", destDir, "init"},
		{"-C", destDir, "remote", "add", "origin", url},
		{"-C", destDir, "fetch", "--depth", "1", "origin", ref},
		{"-C", destDir, "checkout", "FETCH_HEAD"},
	} {
		c := exec.CommandContext(ctx, "git", gitArgs...)
		if out, err := c.CombinedOutput(); err != nil {
			return fmt.Errorf("git %s failed for %s@%s: %w\n%s", strings.Join(gitArgs[2:], " "), url, ref, err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return os.MkdirAll(target, 0o755)
		}

		info, err := d.Info()
		if err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()

		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
		if err != nil {
			return err
		}
		defer out.Close()

		_, err = io.Copy(out, in)
		return err
	})
}
