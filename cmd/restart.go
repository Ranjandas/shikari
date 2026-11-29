/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"fmt"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

var restartCmd = newRestartCmd()

func newRestartCmd() *cobra.Command {
	var clusterName string

	c := &cobra.Command{
		Use:   "restart",
		Short: "Restarts VMs that belong to the named cluster",
		Long: `Restarts VMs that belong to the named cluster by stopping any running
VMs and starting all VMs in the cluster.

Example:

$ shikari restart -n murphy`,
		RunE: func(cmd *cobra.Command, args []string) error {
			instances, err := lima.GetClusterInstances(clusterName)
			if err != nil {
				return err
			}

			if len(instances) == 0 {
				return fmt.Errorf("cluster %s not found", clusterName)
			}

			running := lima.GetInstancesByStatus(instances, "running")
			if len(running) > 0 {
				if err := lima.RunAllContext(cmd.Context(), lima.Names(running), lima.Parallelism(), 0, lima.StopLimaVMContext); err != nil {
					return err
				}
			}

			return lima.RunAllContext(cmd.Context(), lima.Names(instances), lima.Parallelism(), 1, lima.StartLimaVMContext)
		},
	}

	addNameFlag(c, &clusterName, true)

	return c
}

func init() {
	rootCmd.AddCommand(restartCmd)
}
