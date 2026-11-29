/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"context"
	"fmt"
	"strings"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

var copyCmd = newCopyCmd()

func newCopyCmd() *cobra.Command {
	var clusterName string
	var recursive bool
	var copyAll bool
	var copyServers bool
	var copyClients bool
	var copyInstance string

	c := &cobra.Command{
		Use:     "copy <src> <dst>",
		Aliases: []string{"cp"},
		Short:   "Copy files to or from cluster VMs",
		Long: `Copy files to or from cluster VMs (wrapping limactl copy).

Examples:

  # Copy a file to all servers in a cluster (prefix remote path with ':')
  $ shikari copy -n murphy -s ./consul.hcl :/tmp/consul.hcl

  # Copy a file from or to a single instance using short name
  $ shikari copy -n murphy srv-01:/etc/hosts ./hosts
  $ shikari copy -n murphy ./app.conf cli-01:/tmp/app.conf

  # Copy using full VM name
  $ shikari copy murphy-srv-01:/etc/hosts ./hosts`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			src, dst := args[0], args[1]
			hasTargetFlag := copyAll || copyServers || copyClients || copyInstance != ""

			if hasTargetFlag {
				if clusterName == "" {
					return fmt.Errorf("--name/-n is required when using -a, -s, -c or -i")
				}
				return copyToTargets(cmd.Context(), clusterName, copyServers, copyClients, copyInstance, recursive, src, dst)
			}

			return copySingle(cmd.Context(), clusterName, recursive, src, dst)
		},
	}

	addNameFlag(c, &clusterName, false)
	c.Flags().BoolVarP(&recursive, "recursive", "r", false, "copy directories recursively")
	c.Flags().BoolVarP(&copyAll, "all", "a", false, "copy to all running instances in the cluster")
	c.Flags().BoolVarP(&copyServers, "servers", "s", false, "copy to running server instances in the cluster")
	c.Flags().BoolVarP(&copyClients, "clients", "c", false, "copy to running client instances in the cluster")
	c.Flags().StringVarP(&copyInstance, "instance", "i", "", "copy to or from a specific instance (eg: srv-01)")
	c.MarkFlagsMutuallyExclusive("all", "servers", "clients", "instance")
	_ = c.RegisterFlagCompletionFunc("instance", completeClusterInstances(false))

	return c
}

func copyToTargets(ctx context.Context, clusterName string, servers, clients bool, instance string, recursive bool, src, dst string) error {
	srcRemote := strings.HasPrefix(src, ":")
	dstRemote := strings.HasPrefix(dst, ":")
	if srcRemote == dstRemote {
		return fmt.Errorf("specify exactly one remote path prefixed with ':' (eg: shikari copy -n %s -s ./file :/tmp/file)", clusterName)
	}

	clusterInstances, err := lima.GetClusterInstances(clusterName)
	if err != nil {
		return err
	}
	running := lima.GetInstancesByStatus(clusterInstances, "running")
	if len(running) == 0 {
		return fmt.Errorf("there are no running instances in the cluster %s", clusterName)
	}

	targets, err := execTargets(running, clusterName, servers, clients, instance)
	if err != nil {
		return err
	}
	if srcRemote && len(targets) > 1 {
		return fmt.Errorf("copying from multiple VMs into a single destination is not supported; use -i <instance>")
	}

	return lima.RunAllContext(ctx, lima.Names(targets), lima.Parallelism(), 0, func(ctx context.Context, vmName string) error {
		resolvedSrc, resolvedDst := src, dst
		if srcRemote {
			resolvedSrc = vmName + src
		}
		if dstRemote {
			resolvedDst = vmName + dst
		}
		return lima.CopyLimaVMContext(ctx, vmName, recursive, resolvedSrc, resolvedDst)
	})
}

func copySingle(ctx context.Context, clusterName string, recursive bool, src, dst string) error {
	srcVM, srcPath, srcIsRemote := splitRemoteSpec(src)
	dstVM, dstPath, dstIsRemote := splitRemoteSpec(dst)

	if srcIsRemote == dstIsRemote {
		return fmt.Errorf("exactly one of <src> or <dst> must be a remote VM path (eg: srv-01:/path)")
	}

	rawVM := srcVM
	if dstIsRemote {
		rawVM = dstVM
	}

	vmName, err := resolveShellTarget(clusterName, rawVM)
	if err != nil {
		return err
	}

	if srcIsRemote {
		src = vmName + ":" + srcPath
	} else {
		dst = vmName + ":" + dstPath
	}

	return lima.CopyLimaVMContext(ctx, vmName, recursive, src, dst)
}

func splitRemoteSpec(spec string) (vm string, path string, ok bool) {
	vm, path, ok = strings.Cut(spec, ":")
	if !ok || vm == "" || path == "" {
		return "", "", false
	}
	// Avoid mistaking local paths containing ':' after '/' for a VM name.
	if strings.Contains(vm, "/") {
		return "", "", false
	}
	return vm, path, true
}

func init() {
	rootCmd.AddCommand(copyCmd)
}
