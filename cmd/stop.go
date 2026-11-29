/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"fmt"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

var stopCmd = newStopCmd()

func newStopCmd() *cobra.Command {
	var clusterName string

	c := &cobra.Command{
		Use:   "stop",
		Short: "Stops VMs that belong to the named cluster",
		Long: `Stops VMs that belong to the named cluster

Example:

$ shikari stop -n murphy`,
		RunE: func(cmd *cobra.Command, args []string) error {
			instances, err := lima.GetClusterInstances(clusterName)
			if err != nil {
				return err
			}

			if len(instances) == 0 {
				return fmt.Errorf("cluster %s not found", clusterName)
			}

			runningInstances := lima.GetInstancesByStatus(instances, "running")

			if len(runningInstances) == 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "No running instances in the %s cluster to stop.\n", clusterName)
				return nil
			}

			return lima.RunAllContext(cmd.Context(), lima.Names(runningInstances), lima.Parallelism(), 0, lima.StopLimaVMContext)
		},
	}

	addNameFlag(c, &clusterName, true)

	return c
}

func init() {
	rootCmd.AddCommand(stopCmd)
}
