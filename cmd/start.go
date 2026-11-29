/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"fmt"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

var startCmd = newStartCmd()

func newStartCmd() *cobra.Command {
	var clusterName string

	c := &cobra.Command{
		Use:   "start",
		Short: "Starts VMs that belong to the named cluster",
		Long: `Starts VMs that belong to the named cluster

Example:

$ shikari start -n murphy`,
		RunE: func(cmd *cobra.Command, args []string) error {
			instances, err := lima.GetClusterInstances(clusterName)
			if err != nil {
				return err
			}

			if len(instances) == 0 {
				return fmt.Errorf("cluster %s not found", clusterName)
			}

			stoppedInstances := lima.GetInstancesByStatus(instances, "stopped")

			if len(stoppedInstances) == 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "No stopped instances in the %s cluster to start.\n", clusterName)
				return nil
			}

			// A start that fails is retried once, as it is safe to repeat
			return lima.RunAllContext(cmd.Context(), lima.Names(stoppedInstances), lima.Parallelism(), 1, lima.StartLimaVMContext)
		},
	}

	addNameFlag(c, &clusterName, true)

	return c
}

func init() {
	rootCmd.AddCommand(startCmd)
}
