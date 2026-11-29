package lima

import (
	"regexp"
	"strconv"
)

// clusterVMPattern matches the names Shikari gives cluster VMs, eg:
// murphy-srv-01, murphy-cli-02, murphy-vault-01.
var clusterVMPattern = regexp.MustCompile(`^([a-zA-Z0-9]+)-([a-zA-Z0-9]+)-(\d+)$`)

// ClusterName returns the name of the Shikari cluster the VM belongs to, or an
// empty string if the VM is not part of a Shikari cluster.
//
// A VM belongs to a cluster only when its name follows the Shikari naming
// scheme and the SHIKARI_CLUSTER_NAME env var Shikari writes into the Lima
// config names the same cluster. Matching on the name prefix alone would pick
// up unrelated Lima VMs such as "dev-postgres" for the cluster "dev".
func (vm LimaVM) ClusterName() string {
	match := clusterVMPattern.FindStringSubmatch(vm.Name)
	if match == nil {
		return ""
	}

	if vm.Config.Env["SHIKARI_CLUSTER_NAME"] != match[1] {
		return ""
	}

	return match[1]
}

// IsClient reports whether the VM is a client (-cli-) VM of a Shikari cluster.
func (vm LimaVM) IsClient() bool {
	match := clusterVMPattern.FindStringSubmatch(vm.Name)
	return match != nil && match[2] == "cli"
}

// IsServer reports whether the VM is a server (-srv-) VM of a Shikari cluster.
func (vm LimaVM) IsServer() bool {
	match := clusterVMPattern.FindStringSubmatch(vm.Name)
	return match != nil && match[2] == "srv"
}

// Group returns the logical node group of the VM: "server" for -srv-, "client"
// for -cli-, or the custom group name (eg: "vault", "ingress").
func (vm LimaVM) Group() string {
	if g := vm.Config.Env["SHIKARI_VM_GROUP"]; g != "" {
		return g
	}
	match := clusterVMPattern.FindStringSubmatch(vm.Name)
	if match == nil {
		return ""
	}
	switch match[2] {
	case "srv":
		return "server"
	case "cli":
		return "client"
	default:
		return match[2]
	}
}

// GroupToken returns the naming token in the VM name (eg: "srv", "cli", "vault").
func (vm LimaVM) GroupToken() string {
	match := clusterVMPattern.FindStringSubmatch(vm.Name)
	if match == nil {
		return ""
	}
	return match[2]
}

// Index returns the number of a Shikari VM, eg: 2 for murphy-srv-02, or 0 if
// the VM does not follow the Shikari naming scheme.
func (vm LimaVM) Index() int {
	match := clusterVMPattern.FindStringSubmatch(vm.Name)
	if match == nil {
		return 0
	}

	index, err := strconv.Atoi(match[3])
	if err != nil {
		return 0
	}

	return index
}

// FilterClusterInstances returns the instances that belong to the named cluster.
func FilterClusterInstances(instances []LimaVM, clusterName string) []LimaVM {
	var filteredInstances []LimaVM

	if clusterName == "" {
		return filteredInstances
	}

	for _, instance := range instances {
		if instance.ClusterName() == clusterName {
			filteredInstances = append(filteredInstances, instance)
		}
	}

	return filteredInstances
}

// FilterShikariInstances returns the instances that belong to any Shikari cluster.
func FilterShikariInstances(instances []LimaVM) []LimaVM {
	var filteredInstances []LimaVM

	for _, instance := range instances {
		if instance.ClusterName() != "" {
			filteredInstances = append(filteredInstances, instance)
		}
	}

	return filteredInstances
}

// GetClusterInstances returns the Lima VMs that belong to the named cluster.
func GetClusterInstances(clusterName string) ([]LimaVM, error) {
	instances, err := ListInstances()
	if err != nil {
		return nil, err
	}

	return FilterClusterInstances(instances, clusterName), nil
}

// GetClientInstances returns only the client VMs from the given instances.
func GetClientInstances(instances []LimaVM) []LimaVM {
	var filteredInstances []LimaVM

	for _, instance := range instances {
		if instance.IsClient() {
			filteredInstances = append(filteredInstances, instance)
		}
	}

	return filteredInstances
}

// GetServerInstances returns only the server VMs from the given instances.
func GetServerInstances(instances []LimaVM) []LimaVM {
	var filteredInstances []LimaVM

	for _, instance := range instances {
		if instance.IsServer() {
			filteredInstances = append(filteredInstances, instance)
		}
	}

	return filteredInstances
}

// GetGroupInstances returns only the VMs belonging to the named node group
// (accepting "server"/"srv", "client"/"cli", or a custom group name).
func GetGroupInstances(instances []LimaVM, group string) []LimaVM {
	var filtered []LimaVM
	for _, instance := range instances {
		if instance.Group() == group || instance.GroupToken() == group {
			filtered = append(filtered, instance)
		}
	}
	return filtered
}
