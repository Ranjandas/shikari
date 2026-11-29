package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ranjandas/shikari/app/shikari"
	"github.com/spf13/cobra"
)

// addNameFlag adds --name/-n, the cluster the command works on, to cmd. It is
// defined here once, rather than as a persistent flag, as shell, license and
// version don't take a cluster.
func addNameFlag(cmd *cobra.Command, target *string, required bool) {
	usage := "name of the cluster"
	if !required {
		usage = "name of the cluster (default: all clusters)"
	}

	cmd.Flags().StringVarP(target, "name", "n", "", usage)

	if required {
		cmd.MarkFlagRequired("name")
	}

	if cmd.Name() != "create" {
		_ = cmd.RegisterFlagCompletionFunc("name", completeClusterNames)
	}
}

// addResourceFlags adds VM resource and network override flags to create and scale.
func addResourceFlags(cmd *cobra.Command, opts *shikari.ShikariCluster) {
	cmd.Flags().IntVar(&opts.CPUs, "cpus", 0, "number of CPUs per VM, overriding the template")
	cmd.Flags().IntVar(&opts.ServerCPUs, "server-cpus", 0, "number of CPUs for server VMs (overrides --cpus)")
	cmd.Flags().IntVar(&opts.ClientCPUs, "client-cpus", 0, "number of CPUs for client VMs (overrides --cpus)")
	cmd.Flags().StringVar(&opts.Memory, "memory", "", "memory per VM, overriding the template (eg: 4GiB)")
	cmd.Flags().StringVar(&opts.ServerMemory, "server-memory", "", "memory for server VMs (overrides --memory)")
	cmd.Flags().StringVar(&opts.ClientMemory, "client-memory", "", "memory for client VMs (overrides --memory)")
	cmd.Flags().StringVar(&opts.Disk, "disk", "", "disk size per VM, overriding the template (eg: 50GiB)")
	cmd.Flags().StringVar(&opts.ServerDisk, "server-disk", "", "disk size for server VMs (overrides --disk)")
	cmd.Flags().StringVar(&opts.ClientDisk, "client-disk", "", "disk size for client VMs (overrides --disk)")
	cmd.Flags().StringVar(&opts.Network, "network", "", "network backend override (eg: vzNAT, lima:shared, lima:user-v2)")
}

// parseGroupSpecs parses repeated --group flags in the form "name=count",
// eg: "vault=1", "ingress=2".
func parseGroupSpecs(raw []string) ([]shikari.NodeGroup, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	groups := make([]shikari.NodeGroup, 0, len(raw))
	for _, spec := range raw {
		name, countStr, ok := strings.Cut(spec, "=")
		name = strings.TrimSpace(name)
		countStr = strings.TrimSpace(countStr)
		if !ok || name == "" || countStr == "" {
			return nil, fmt.Errorf("invalid --group value %q, expected name=count (eg: vault=1)", spec)
		}
		n, err := strconv.Atoi(countStr)
		if err != nil || n < 0 || n > 255 {
			return nil, fmt.Errorf("invalid count in --group %q: must be between 0 and 255", spec)
		}
		groups = append(groups, shikari.NodeGroup{Name: name, Count: uint8(n)})
	}
	return groups, nil
}
