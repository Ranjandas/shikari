/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

var execCmd = newExecCmd()

func newExecCmd() *cobra.Command {
	var clusterName string
	var quiet bool
	var parallel bool
	var execAll bool
	var execServers bool
	var execClients bool
	var execGroup string
	var execInstance string

	c := &cobra.Command{
		Use:   "exec",
		Short: "Execute commands inside the VMs",
		Long: `Execute commands inside the VMs.

You can run commands against specific class of servers (clients, servers or all)
or a single instance. A single argument is run by a shell inside the VM, so it
can use pipes and variables. Multiple arguments are run as-is, keeping their
quoting. The exit status is the worst exit status of the remote commands.

For example:

$ shikari exec -n murphy -s sudo systemctl is-enabled consul
$ shikari exec -n murphy -a --parallel 'cat /etc/hosts | grep srv'
$ shikari exec -n murphy -i srv-01 -- sh -c 'echo $HOSTNAME'`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return fmt.Errorf("no commands provided as args to execute")
			}

			if !execAll && !execServers && !execClients && execGroup == "" && execInstance == "" {
				return fmt.Errorf("no target given, pass one of -a, -s, -c, -g or -i")
			}

			clusterInstances, err := lima.GetClusterInstances(clusterName)
			if err != nil {
				return err
			}

			instances := lima.GetInstancesByStatus(clusterInstances, "running")

			if len(instances) == 0 {
				return fmt.Errorf("there are no running instances in the cluster %s", clusterName)
			}

			var targets []lima.LimaVM
			if execGroup != "" {
				targets = lima.GetGroupInstances(instances, execGroup)
				if len(targets) == 0 {
					return fmt.Errorf("no running instances in group %q of cluster %s", execGroup, clusterName)
				}
			} else {
				targets, err = execTargets(instances, clusterName, execServers, execClients, execInstance)
				if err != nil {
					return err
				}
			}

			if parallel {
				return runExecParallel(cmd, targets, args, quiet)
			}

			// keep running against the remaining VMs when one fails, and exit
			// with the worst exit status of the remote commands
			var errs []error
			worst := 0
			for _, vm := range targets {
				if err := lima.ExecLimaVMContext(cmd.Context(), vm.Name, args, quiet); err != nil {
					errs = append(errs, err)

					var exitErr *exec.ExitError
					if errors.As(err, &exitErr) && exitErr.ExitCode() > worst {
						worst = exitErr.ExitCode()
					}
				}
			}

			if len(errs) == 0 {
				return nil
			}

			return &exitCodeError{code: worst, err: errors.Join(errs...)}
		},
	}

	c.Flags().BoolVarP(&quiet, "quiet", "q", false, "prints only the output of the commands without headers")
	c.Flags().BoolVarP(&parallel, "parallel", "p", false, "run commands across target VMs in parallel")
	c.Flags().BoolVarP(&execClients, "clients", "c", false, "run commands against client instances in the cluster")
	c.Flags().BoolVarP(&execServers, "servers", "s", false, "run commands against server instances in the cluster")
	c.Flags().BoolVarP(&execAll, "all", "a", false, "run commands against all instances in the cluster")
	c.Flags().StringVarP(&execGroup, "group", "g", "", "run commands against instances in the named node group")
	c.Flags().StringVarP(&execInstance, "instance", "i", "", "name of the specific instance to run the command against")
	addNameFlag(c, &clusterName, true)

	c.MarkFlagsMutuallyExclusive("clients", "servers", "all", "group", "instance")
	_ = c.RegisterFlagCompletionFunc("instance", completeClusterInstances(false))

	return c
}

func runExecParallel(cmd *cobra.Command, targets []lima.LimaVM, args []string, quiet bool) error {
	type result struct {
		stdout bytes.Buffer
		stderr bytes.Buffer
		err    error
	}

	results := make([]result, len(targets))
	indexByName := make(map[string]int, len(targets))
	names := make([]string, len(targets))
	for i, vm := range targets {
		names[i] = vm.Name
		indexByName[vm.Name] = i
	}

	_ = lima.RunAllContext(cmd.Context(), names, lima.Parallelism(), 0, func(ctx context.Context, vmName string) error {
		idx := indexByName[vmName]
		results[idx].err = lima.ExecLimaVMTo(ctx, vmName, args, &results[idx].stdout, &results[idx].stderr)
		return nil
	})

	var errs []error
	worst := 0
	for i, vm := range targets {
		if !quiet {
			fmt.Fprintf(cmd.OutOrStdout(), "\nRunning command against: %s\n\n", vm.Name)
		}
		if results[i].stdout.Len() > 0 {
			_, _ = cmd.OutOrStdout().Write(results[i].stdout.Bytes())
		}
		if results[i].stderr.Len() > 0 {
			_, _ = cmd.ErrOrStderr().Write(results[i].stderr.Bytes())
		}
		if results[i].err != nil {
			errs = append(errs, results[i].err)
			var exitErr *exec.ExitError
			if errors.As(results[i].err, &exitErr) && exitErr.ExitCode() > worst {
				worst = exitErr.ExitCode()
			}
		}
	}

	if len(errs) == 0 {
		return nil
	}

	return &exitCodeError{code: worst, err: errors.Join(errs...)}
}

var instanceSelectorPattern = regexp.MustCompile(`^([a-zA-Z0-9]+)-(\d+)$`)

// execTargets returns the instances selected by the -s, -c or -i flags, or all
// instances when none of them is given (-a).
func execTargets(instances []lima.LimaVM, clusterName string, servers bool, clients bool, instance string) ([]lima.LimaVM, error) {
	switch {
	case servers:
		return lima.GetServerInstances(instances), nil
	case clients:
		return lima.GetClientInstances(instances), nil
	case instance != "":
		// accept srv-01, srv-1, vault-01 or murphy-srv-01, but never a partial match
		match := instanceSelectorPattern.FindStringSubmatch(strings.TrimPrefix(instance, clusterName+"-"))
		if match == nil {
			return nil, fmt.Errorf("invalid instance name %q, expected eg: srv-01 or cli-02", instance)
		}

		index, _ := strconv.Atoi(match[2])
		for _, vm := range instances {
			if vm.Index() == index && (vm.GroupToken() == match[1] || vm.Group() == match[1]) {
				return []lima.LimaVM{vm}, nil
			}
		}

		return nil, fmt.Errorf("no running instance %s in cluster %s", instance, clusterName)
	default:
		return instances, nil
	}
}

func init() {
	rootCmd.AddCommand(execCmd)
}
