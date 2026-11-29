/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"fmt"

	"github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

var shellCmd = newShellCmd()

func newShellCmd() *cobra.Command {
	var clusterName string

	c := &cobra.Command{
		Use:   "shell <vm-name | instance>",
		Short: "Get a shell inside the VM",
		Long: `Get a shell inside the VM.

Pass the full VM name (eg: shikari shell murphy-srv-01), or pass -n with the
short instance name (eg: shikari shell -n murphy srv-01).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return fmt.Errorf("no instance name passed")
			}

			vmName, err := resolveShellTarget(clusterName, args[0])
			if err != nil {
				return err
			}

			return lima.ShellLimaVM(vmName)
		},
	}

	addNameFlag(c, &clusterName, false)
	c.ValidArgsFunction = completeShellArgs

	return c
}

func resolveShellTarget(clusterName string, target string) (string, error) {
	if clusterName != "" {
		clusterInstances, err := lima.GetClusterInstances(clusterName)
		if err != nil {
			return "", err
		}

		running := lima.GetInstancesByStatus(clusterInstances, "running")
		if len(running) == 0 {
			return "", fmt.Errorf("there are no running instances in the cluster %s", clusterName)
		}

		matched, err := execTargets(running, clusterName, false, false, target)
		if err != nil {
			return "", err
		}

		return matched[0].Name, nil
	}

	vm, err := lima.GetInstance(target)
	if err != nil {
		return "", err
	}

	if vm.Name == "" || vm.Status != "Running" {
		return "", fmt.Errorf("no running instance found with the name \"%s\"", target)
	}

	return vm.Name, nil
}

func init() {
	rootCmd.AddCommand(shellCmd)
}
