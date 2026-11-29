package shikari

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	lima "github.com/ranjandas/shikari/app/lima"
)

func (c ShikariCluster) CreateCluster(scale bool) error {
	return c.CreateClusterContext(context.Background(), scale)
}

func (c ShikariCluster) CreateClusterContext(ctx context.Context, scale bool) error {

	if !c.validateName() {
		return fmt.Errorf("invalid cluster name %q: cluster name can only contain alphanumeric characters", c.Name)
	}

	if err := c.validateGroups(); err != nil {
		return err
	}

	instances, err := lima.GetClusterInstances(c.Name)
	if err != nil {
		return err
	}

	existingServers := lima.GetServerInstances(instances)
	existingClients := lima.GetClientInstances(instances)
	serverCount, clientCount := uint8(len(existingServers)), uint8(len(existingClients))

	var vmsToCreate, vmsToDestroy []string
	groupByVM := map[string]NodeGroup{}

	if scale {
		targetServers, targetClients := c.targetCounts(scale, serverCount, clientCount)

		serversToCreate, serversToDestroy := c.planRole("srv", existingServers, targetServers)
		clientsToCreate, clientsToDestroy := c.planRole("cli", existingClients, targetClients)

		vmsToCreate = append(serversToCreate, clientsToCreate...)
		vmsToDestroy = append(serversToDestroy, clientsToDestroy...)

		remainingCustom := 0
		scaledGroups := map[string]bool{}
		for _, g := range c.Groups {
			scaledGroups[g.Name] = true
			existingGroup := lima.GetGroupInstances(instances, g.Name)
			toCreate, toDestroy := c.planRole(g.Name, existingGroup, g.Count)
			for _, name := range toCreate {
				groupByVM[name] = g
			}
			vmsToCreate = append(vmsToCreate, toCreate...)
			vmsToDestroy = append(vmsToDestroy, toDestroy...)
			remainingCustom += int(g.Count)
		}
		for _, vm := range instances {
			tok := vm.GroupToken()
			if tok != "srv" && tok != "cli" && !scaledGroups[tok] {
				remainingCustom++
			}
		}

		if targetServers == 0 && targetClients == 0 && remainingCustom == 0 {
			return fmt.Errorf("scaling cluster %s to 0 servers and 0 clients would remove all its VMs, use destroy instead", c.Name)
		}

		if len(vmsToDestroy) > 0 && !c.Force {
			return fmt.Errorf("the following VMs will have to be destroyed: %s. Rerun the command with -f to force the scale down", strings.Join(vmsToDestroy, ","))
		}
	} else {
		// start index from 1 if not a scaling request
		vmsToCreate = append(vmsToCreate, c.generateServerInstanceNames(1, int(c.NumServers))...)
		vmsToCreate = append(vmsToCreate, c.generateClientInstanceNames(1, int(c.NumClients))...)
		for _, g := range c.Groups {
			names := c.generateGroupInstanceNames(g.Name, 1, int(g.Count))
			for _, name := range names {
				groupByVM[name] = g
			}
			vmsToCreate = append(vmsToCreate, names...)
		}
	}

	tmpl, err := templateLocator(c.Template)
	if err != nil {
		return err
	}

	setter := yqSetter{}

	// example: --set '.env.SHIKARI_CLUSTER_NAME = ("bXVycGh5" | @base64d) | ...'
	setter.setEnv("SHIKARI_CLUSTER_NAME", c.Name)

	// record the template, so that scale can create matching VMs
	setter.setEnv("SHIKARI_TEMPLATE", tmpl)

	// name the scenario after the template, unless the template names it
	setter.setEnvDefault("SHIKARI_SCENARIO_NAME", scenarioName(tmpl))

	// append server and client count variables
	targetServers, targetClients := c.targetCounts(scale, serverCount, clientCount)
	setter.setEnv("SHIKARI_SERVER_COUNT", fmt.Sprintf("%d", targetServers))
	setter.setEnv("SHIKARI_CLIENT_COUNT", fmt.Sprintf("%d", targetClients))
	setter.setEnv("SHIKARI_LAUNCH_MODE", launchMode(scale))

	// append user defined environment variable
	if err := c.generateEnvArgs(&setter); err != nil {
		return err
	}

	if userKeys := userEnvKeys(c.EnvVars); len(userKeys) > 0 {
		_ = setter.setEnv("SHIKARI_USER_ENV_KEYS", strings.Join(userKeys, ","))
	}

	var errs []error

	if len(vmsToCreate) > 0 {
		if err := c.validateResources(); err != nil {
			return err
		}

		if len(c.ImgPath) > 0 {
			absolutePath, err := filepath.Abs(c.ImgPath)
			if err != nil {
				return fmt.Errorf("cannot find the absolute path of the image %s: %w", c.ImgPath, err)
			}

			// The image format (qcow2, raw, ...) is left to Lima to validate
			if err := checkImage(absolutePath); err != nil {
				return err
			}

			// Override the image from the template and record for scale
			setter.exprs = append(setter.exprs, ".images = [{}]")
			setter.set(".images[0].location", absolutePath)
			if c.Arch != "" {
				setter.set(".images[0].arch", c.Arch)
			}
			_ = setter.setEnv("SHIKARI_IMAGE", absolutePath)
		}

		if c.Network != "" {
			setter.setNetwork(c.Network)
			_ = setter.setEnv("SHIKARI_NETWORK", c.Network)
		}

		// A spawn that fails is not retried, as the half-created VM would make the
		// retry fail with a different error
		var createdMu sync.Mutex
		var created []string

		spawnBatch := func(batch []string, batchSetter yqSetter) error {
			return lima.RunAllContext(ctx, batch, lima.Parallelism(), 0, func(ctx context.Context, vmName string) error {
				vmSetter := batchSetter.clone()
				vmArch := c.Arch
				vmTmpl := tmpl

				if g, isCustom := groupByVM[vmName]; isCustom {
					_ = vmSetter.setEnv("SHIKARI_VM_MODE", g.Name)
					_ = vmSetter.setEnv("SHIKARI_VM_GROUP", g.Name)
					if g.Arch != "" {
						vmArch = g.Arch
					}
					if g.Template != "" {
						gtmpl, err := templateLocator(g.Template)
						if err != nil {
							return err
						}
						vmTmpl = gtmpl
						_ = vmSetter.setEnv("SHIKARI_TEMPLATE", gtmpl)
					}
					if g.Image != "" {
						absImg, err := filepath.Abs(g.Image)
						if err != nil {
							return fmt.Errorf("cannot find the absolute path of the image %s: %w", g.Image, err)
						}
						if err := checkImage(absImg); err != nil {
							return err
						}
						vmSetter.exprs = append(vmSetter.exprs, ".images = [{}]")
						vmSetter.set(".images[0].location", absImg)
						if vmArch != "" {
							vmSetter.set(".images[0].arch", vmArch)
						}
						_ = vmSetter.setEnv("SHIKARI_IMAGE", absImg)
					}
					for _, e := range g.EnvVars {
						kv := strings.SplitN(e, "=", 2)
						if len(kv) != 2 || kv[0] == "" || kv[1] == "" {
							return fmt.Errorf("invalid env format for %q, expected key=value", kv[0])
						}
						if err := vmSetter.setEnv(kv[0], kv[1]); err != nil {
							return fmt.Errorf("invalid env format: %w", err)
						}
					}

					cpus, memory, disk := c.CPUs, c.Memory, c.Disk
					if g.CPUs > 0 {
						cpus = g.CPUs
					}
					if g.Memory != "" {
						memory = g.Memory
					}
					if g.Disk != "" {
						disk = g.Disk
					}
					if cpus > 0 {
						vmSetter.setInt(".cpus", cpus)
						_ = vmSetter.setEnv("SHIKARI_CPUS", strconv.Itoa(cpus))
					}
					if memory != "" {
						vmSetter.set(".memory", memory)
						_ = vmSetter.setEnv("SHIKARI_MEMORY", memory)
					}
					if disk != "" {
						vmSetter.set(".disk", disk)
						_ = vmSetter.setEnv("SHIKARI_DISK", disk)
					}
				} else {
					mode := c.getInstanceMode(vmName)
					_ = vmSetter.setEnv("SHIKARI_VM_MODE", mode)
					_ = vmSetter.setEnv("SHIKARI_VM_GROUP", mode)

					cpus, memory, disk := c.resourcesForMode(mode)
					if cpus > 0 {
						vmSetter.setInt(".cpus", cpus)
						_ = vmSetter.setEnv("SHIKARI_CPUS", strconv.Itoa(cpus))
					}
					if memory != "" {
						vmSetter.set(".memory", memory)
						_ = vmSetter.setEnv("SHIKARI_MEMORY", memory)
					}
					if disk != "" {
						vmSetter.set(".disk", disk)
						_ = vmSetter.setEnv("SHIKARI_DISK", disk)
					}
				}

				if err := lima.SpawnLimaVMContext(ctx, vmName, vmArch, vmTmpl, vmSetter.expression()); err != nil {
					return err
				}

				createdMu.Lock()
				created = append(created, vmName)
				createdMu.Unlock()
				return nil
			})
		}

		var spawnErr error
		if !scale && c.Ordered {
			servers, clients := splitByRole(vmsToCreate, c.Name)
			if len(servers) > 0 {
				spawnErr = spawnBatch(servers, setter)
			}
			if spawnErr == nil && len(clients) > 0 {
				clientSetter := setter.clone()
				if serverIPs := collectServerIPs(servers); len(serverIPs) > 0 {
					_ = clientSetter.setEnv("SHIKARI_SERVER_IPS", strings.Join(serverIPs, ","))
				}
				spawnErr = spawnBatch(clients, clientSetter)
			}
		} else {
			spawnErr = spawnBatch(vmsToCreate, setter)
		}

		if spawnErr != nil {
			errs = append(errs, spawnErr)
			if !scale && c.Rollback && len(created) > 0 {
				rollbackCtx := context.WithoutCancel(ctx)
				if rbErr := lima.RunAllContext(rollbackCtx, created, lima.Parallelism(), 1, func(ctx context.Context, vmName string) error {
					return lima.DeleteLimaVMContext(ctx, vmName, true)
				}); rbErr != nil {
					errs = append(errs, fmt.Errorf("rollback failed: %w", rbErr))
				}
			}
		}
	}

	if len(vmsToDestroy) > 0 {
		readyToDelete := vmsToDestroy
		if c.PreDestroy != "" {
			var hookMu sync.Mutex
			readyToDelete = make([]string, 0, len(vmsToDestroy))
			hookErr := lima.RunAllContext(ctx, vmsToDestroy, lima.Parallelism(), 0, func(ctx context.Context, vmName string) error {
				if err := lima.ExecLimaVMContext(ctx, vmName, []string{c.PreDestroy}, false); err != nil {
					return fmt.Errorf("pre-destroy hook failed on %s: %w", vmName, err)
				}
				hookMu.Lock()
				readyToDelete = append(readyToDelete, vmName)
				hookMu.Unlock()
				return nil
			})
			if hookErr != nil {
				errs = append(errs, hookErr)
			}
		}

		if len(readyToDelete) > 0 {
			err := lima.RunAllContext(ctx, readyToDelete, lima.Parallelism(), 1, func(ctx context.Context, vmName string) error {
				return lima.DeleteLimaVMContext(ctx, vmName, c.Force)
			})
			if err != nil {
				errs = append(errs, err)
			}
		}
	}

	return errors.Join(errs...)
}

func (c ShikariCluster) generateServerInstanceNames(start int, end int) []string {

	s := make([]string, 0)

	for n := start; n <= end; n++ {
		name := fmt.Sprintf("%s-srv-%02d", c.Name, n)

		s = append(s, name)
	}
	return s
}

func (c ShikariCluster) generateClientInstanceNames(start int, end int) []string {
	return c.generateGroupInstanceNames("cli", start, end)
}

func (c ShikariCluster) generateGroupInstanceNames(group string, start int, end int) []string {
	s := make([]string, 0)

	for n := start; n <= end; n++ {
		name := fmt.Sprintf("%s-%s-%02d", c.Name, group, n)

		s = append(s, name)
	}
	return s
}

var groupNamePattern = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

func (c ShikariCluster) validateGroups() error {
	seen := map[string]bool{}
	for _, g := range c.Groups {
		if !groupNamePattern.MatchString(g.Name) {
			return fmt.Errorf("invalid group name %q: group name can only contain alphanumeric characters", g.Name)
		}
		lower := strings.ToLower(g.Name)
		if lower == "srv" || lower == "cli" || lower == "server" || lower == "client" {
			return fmt.Errorf("group name %q is reserved; use --servers/--clients instead", g.Name)
		}
		if seen[g.Name] {
			return fmt.Errorf("duplicate group name %q", g.Name)
		}
		seen[g.Name] = true

		if g.CPUs < 0 {
			return fmt.Errorf("invalid cpus %d for group %q: must be greater than 0", g.CPUs, g.Name)
		}
		if g.Memory != "" && !sizePattern.MatchString(strings.TrimSpace(g.Memory)) {
			return fmt.Errorf("invalid memory %q for group %q: expected a size such as 4GiB or 50GB", g.Memory, g.Name)
		}
		if g.Disk != "" && !sizePattern.MatchString(strings.TrimSpace(g.Disk)) {
			return fmt.Errorf("invalid disk %q for group %q: expected a size such as 4GiB or 50GB", g.Disk, g.Name)
		}
	}
	return nil
}

func (c ShikariCluster) generateEnvArgs(setter *yqSetter) error {
	envs := c.EnvVars

	for _, e := range envs {
		kv := strings.SplitN(e, "=", 2)

		// never include the value in errors, it can be a license
		if len(kv) != 2 || kv[0] == "" || kv[1] == "" {
			return fmt.Errorf("invalid env format for %q, expected key=value", kv[0])
		}

		if err := setter.setEnv(kv[0], kv[1]); err != nil {
			return fmt.Errorf("invalid env format: %w", err)
		}
	}

	return nil
}

// checkImage returns an error if the image file can't be used, eg: a typo in
// --image.
func checkImage(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("cannot use the image: %w", err)
	}

	if info.IsDir() {
		return fmt.Errorf("cannot use the image %s: it is a directory", path)
	}

	return nil
}

func (c ShikariCluster) getInstanceMode(instanceName string) string {
	mode := "server"

	if strings.HasPrefix(instanceName, fmt.Sprintf("%s-cli-", c.Name)) {
		mode = "client"
	}

	return mode
}

func (c ShikariCluster) validateName() bool {
	pattern := `^([a-zA-Z0-9]+)$`
	regex, _ := regexp.Compile(pattern)

	return regex.MatchString(c.Name)
}

// targetCounts returns the number of servers and clients the cluster will
// have once the command completes. When scaling, a role whose count was not
// given keeps its current count.
func (c ShikariCluster) targetCounts(scale bool, serverCount, clientCount uint8) (uint8, uint8) {
	servers, clients := c.NumServers, c.NumClients

	if scale {
		if !c.ServersSet {
			servers = serverCount
		}
		if !c.ClientsSet {
			clients = clientCount
		}
	}

	return servers, clients
}

// planRole returns the names of the VMs to create and to destroy to bring a
// role ("srv" or "cli") from the existing VMs to target VMs. New VMs take the
// lowest free numbers, so gaps left by deleted VMs are filled instead of
// colliding with existing names. Scaling down removes the highest numbers.
func (c ShikariCluster) planRole(role string, existing []lima.LimaVM, target uint8) ([]string, []string) {
	var toCreate, toDestroy []string

	used := make(map[int]bool)
	for _, vm := range existing {
		used[vm.Index()] = true
	}

	for n := 1; len(existing)+len(toCreate) < int(target); n++ {
		if !used[n] {
			toCreate = append(toCreate, fmt.Sprintf("%s-%s-%02d", c.Name, role, n))
		}
	}

	if len(existing) > int(target) {
		sorted := append([]lima.LimaVM{}, existing...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].Index() > sorted[j].Index() })

		for _, vm := range sorted[:len(existing)-int(target)] {
			toDestroy = append(toDestroy, vm.Name)
		}
	}

	return toCreate, toDestroy
}

// templateLocator returns the template argument for `limactl start`. Template
// files are made absolute, so the recorded SHIKARI_TEMPLATE works from any
// directory.
func templateLocator(template string) (string, error) {
	lower := strings.ToLower(template)

	switch {
	case strings.Contains(template, "://"):
		return template, nil
	case strings.HasSuffix(lower, ".yml") || strings.HasSuffix(lower, ".yaml"):
		absolutePath, err := filepath.Abs(template)
		if err != nil {
			return "", fmt.Errorf("cannot find the absolute path of the template %s: %w", template, err)
		}
		return absolutePath, nil
	default:
		return fmt.Sprintf("template://%s", template), nil
	}
}

// scenarioName returns the scenario name for a template: its file name
// without the extension, eg: nomad for template://nomad or ./nomad.yaml.
// Templates of shikari-scenarios are all named hashibox.yaml, so those are
// named after their directory, eg: nomad-consul-quickstart for
// scenarios/nomad-consul-quickstart/hashibox.yaml.
func scenarioName(template string) string {
	if _, rest, found := strings.Cut(template, "://"); found {
		template = rest
	}

	template = strings.TrimRight(template, "/")
	name := path.Base(template)
	name = strings.TrimSuffix(name, path.Ext(name))

	if name == "hashibox" {
		if dir := path.Base(path.Dir(template)); dir != "." && dir != "/" {
			return dir
		}
	}

	return name
}

// InheritFlags reports which create/scale flags were explicitly passed on the
// command line so InheritFromCluster preserves user overrides.
type InheritFlags struct {
	Arch         bool
	Template     bool
	Image        bool
	Network      bool
	CPUs         bool
	ServerCPUs   bool
	ClientCPUs   bool
	Memory       bool
	ServerMemory bool
	ClientMemory bool
	Disk         bool
	ServerDisk   bool
	ClientDisk   bool
}

// InheritFrom makes a scale request create VMs like the existing VM of the
// cluster: arch and template are taken from it unless set on the command line.
// It returns a warning when the template could not be inherited.
func (c *ShikariCluster) InheritFrom(vm lima.LimaVM, archSet bool, templateSet bool) string {
	return c.InheritFromCluster([]lima.LimaVM{vm}, InheritFlags{Arch: archSet, Template: templateSet})
}

// InheritFromCluster populates unset fields on a scale request from the
// SHIKARI_* metadata recorded on existing cluster VMs at create time.
func (c *ShikariCluster) InheritFromCluster(instances []lima.LimaVM, set InheritFlags) string {
	if len(instances) == 0 {
		return ""
	}

	ref := instances[0]
	if !set.Arch && ref.Arch != "" {
		c.Arch = ref.Arch
	}

	if !set.Image && c.ImgPath == "" {
		if img := ref.Config.Env["SHIKARI_IMAGE"]; img != "" {
			c.ImgPath = img
		}
	}

	if !set.Network && c.Network == "" {
		if net := ref.Config.Env["SHIKARI_NETWORK"]; net != "" {
			c.Network = net
		}
	}

	inheritRoleResources := func(roleVMs []lima.LimaVM, fallback lima.LimaVM, cpusDst *int, memDst *string, diskDst *string, cpusSet, memSet, diskSet bool) {
		src := fallback
		if len(roleVMs) > 0 {
			src = roleVMs[0]
		}
		if !cpusSet && !set.CPUs && *cpusDst == 0 {
			if v, err := strconv.Atoi(src.Config.Env["SHIKARI_CPUS"]); err == nil && v > 0 {
				*cpusDst = v
			}
		}
		if !memSet && !set.Memory && *memDst == "" {
			if v := src.Config.Env["SHIKARI_MEMORY"]; v != "" {
				*memDst = v
			}
		}
		if !diskSet && !set.Disk && *diskDst == "" {
			if v := src.Config.Env["SHIKARI_DISK"]; v != "" {
				*diskDst = v
			}
		}
	}

	servers := lima.GetServerInstances(instances)
	clients := lima.GetClientInstances(instances)
	inheritRoleResources(servers, ref, &c.ServerCPUs, &c.ServerMemory, &c.ServerDisk, set.ServerCPUs, set.ServerMemory, set.ServerDisk)
	inheritRoleResources(clients, ref, &c.ClientCPUs, &c.ClientMemory, &c.ClientDisk, set.ClientCPUs, set.ClientMemory, set.ClientDisk)

	// Inherit recorded non-license user env vars unless overridden via --env
	if keysRaw := ref.Config.Env["SHIKARI_USER_ENV_KEYS"]; keysRaw != "" {
		existingKeys := map[string]bool{}
		for _, e := range c.EnvVars {
			if k, _, ok := strings.Cut(e, "="); ok {
				existingKeys[k] = true
			}
		}
		for _, key := range strings.Split(keysRaw, ",") {
			key = strings.TrimSpace(key)
			if key == "" || existingKeys[key] {
				continue
			}
			if val, ok := ref.Config.Env[key]; ok && val != "" {
				c.EnvVars = append(c.EnvVars, key+"="+val)
			}
		}
	}

	if set.Template {
		return ""
	}

	if template := ref.Config.Env["SHIKARI_TEMPLATE"]; template != "" {
		c.Template = template
		return ""
	}

	return fmt.Sprintf("cluster %s does not record the template it was created with, using %s. Pass -t to choose another", c.Name, c.Template)
}

func userEnvKeys(envVars []string) []string {
	seen := map[string]bool{}
	var keys []string
	for _, e := range envVars {
		k, _, ok := strings.Cut(e, "=")
		if !ok || k == "" {
			continue
		}
		if strings.HasPrefix(k, "SHIKARI_") || strings.HasSuffix(k, "_LICENSE") {
			continue
		}
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

func launchMode(scale bool) string {
	if scale {
		return "scale"
	}

	return "create"
}

var sizePattern = regexp.MustCompile(`(?i)^\d+(\.\d+)?\s*(b|[kmgtpe]i?b?)$`)

func (c ShikariCluster) validateResources() error {
	for flag, cpus := range map[string]int{
		"--cpus":        c.CPUs,
		"--server-cpus": c.ServerCPUs,
		"--client-cpus": c.ClientCPUs,
	} {
		if cpus < 0 {
			return fmt.Errorf("invalid %s %d: must be greater than 0", flag, cpus)
		}
	}

	for flag, size := range map[string]string{
		"--memory":        c.Memory,
		"--server-memory": c.ServerMemory,
		"--client-memory": c.ClientMemory,
		"--disk":          c.Disk,
		"--server-disk":   c.ServerDisk,
		"--client-disk":   c.ClientDisk,
	} {
		if size != "" && !sizePattern.MatchString(strings.TrimSpace(size)) {
			return fmt.Errorf("invalid %s %q: expected a size such as 4GiB or 50GB", flag, size)
		}
	}

	if c.Network != "" && strings.TrimSpace(strings.TrimPrefix(c.Network, "lima:")) == "" {
		return fmt.Errorf("invalid --network %q: network name cannot be empty", c.Network)
	}

	return nil
}

func (c ShikariCluster) resourcesForMode(mode string) (int, string, string) {
	cpus, memory, disk := c.CPUs, c.Memory, c.Disk

	switch mode {
	case "server":
		if c.ServerCPUs > 0 {
			cpus = c.ServerCPUs
		}
		if c.ServerMemory != "" {
			memory = c.ServerMemory
		}
		if c.ServerDisk != "" {
			disk = c.ServerDisk
		}
	case "client":
		if c.ClientCPUs > 0 {
			cpus = c.ClientCPUs
		}
		if c.ClientMemory != "" {
			memory = c.ClientMemory
		}
		if c.ClientDisk != "" {
			disk = c.ClientDisk
		}
	}

	return cpus, memory, disk
}

func splitByRole(vmNames []string, clusterName string) (servers, others []string) {
	serverPrefix := fmt.Sprintf("%s-srv-", clusterName)
	for _, name := range vmNames {
		if strings.HasPrefix(name, serverPrefix) {
			servers = append(servers, name)
		} else {
			others = append(others, name)
		}
	}
	return servers, others
}

func collectServerIPs(serverNames []string) []string {
	if len(serverNames) == 0 {
		return nil
	}

	vms := make([]lima.LimaVM, 0, len(serverNames))
	for _, name := range serverNames {
		vms = append(vms, lima.LimaVM{Name: name, Status: "Running"})
	}

	addresses := lima.GetIPAddresses(vms)
	sorted := append([]string{}, serverNames...)
	sort.Strings(sorted)

	var ips []string
	for _, name := range sorted {
		if ip := addresses[name]; ip != "" {
			ips = append(ips, ip)
		}
	}
	return ips
}
