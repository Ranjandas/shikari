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

var destroyCmd = newDestroyCmd()

func newDestroyCmd() *cobra.Command {
	var clusterName string
	var force bool

	c := &cobra.Command{
		Use:   "destroy",
		Short: "Destroys VMs that belong to the named cluster",
		Long: `Destroys VMs that belong to the named cluster

Example:

$ shikari destroy -n murphy`,
		RunE: func(cmd *cobra.Command, args []string) error {
			allInstances, err := lima.GetClusterInstances(clusterName)
			if err != nil {
				return err
			}

			if len(allInstances) == 0 {
				return fmt.Errorf("no instances in the cluster %s", clusterName)
			}

			if force {
				return destroyVM(cmd.Context(), allInstances, true)
			}

			if blocking := notStopped(allInstances); len(blocking) > 0 {
				return fmt.Errorf("cannot destroy cluster %s, these instances are not stopped: %s. Stop them or rerun the command with -f", clusterName, strings.Join(blocking, ", "))
			}

			return destroyVM(cmd.Context(), allInstances, false)
		},
	}

	addNameFlag(c, &clusterName, true)
	c.Flags().BoolVarP(&force, "force", "f", false, "force destruction of the cluster even when VMs are running")

	return c
}

func init() {
	rootCmd.AddCommand(destroyCmd)
}

// notStopped returns "name (status)" for every instance that is not stopped,
// eg: running or broken VMs, which block a destroy without -f.
func notStopped(instances []lima.LimaVM) []string {
	var blocking []string

	for _, instance := range instances {
		if strings.ToLower(instance.Status) != "stopped" {
			blocking = append(blocking, fmt.Sprintf("%s (%s)", instance.Name, instance.Status))
		}
	}

	return blocking
}

func destroyVM(ctx context.Context, instances []lima.LimaVM, force bool) error {
	// A delete that fails is retried once, as it is safe to repeat
	return lima.RunAllContext(ctx, lima.Names(instances), lima.Parallelism(), 1, func(ctx context.Context, vmName string) error {
		return lima.DeleteLimaVMContext(ctx, vmName, force)
	})
}
