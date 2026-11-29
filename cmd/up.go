/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"fmt"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/ranjandas/shikari/app/spec"
	"github.com/spf13/cobra"
)

var (
	upCmd   = newUpCmd()
	downCmd = newDownCmd()
)

func newUpCmd() *cobra.Command {
	var file string
	var force bool

	c := &cobra.Command{
		Use:   "up",
		Short: "Create or reconcile a cluster from a shikari.yaml manifest",
		Long: `Create or reconcile a cluster declared in shikari.yaml.

If the cluster does not exist, it is created. If it already exists, any stopped
VMs are started and node counts are scaled to match the manifest (pass --force
to allow scaling down).

Example:

$ shikari up
$ shikari up -f path/to/shikari.yaml`,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := spec.Load(file)
			if err != nil {
				return err
			}

			cluster := s.ToCluster(defaultArch())
			cluster.Force = force

			if s.Scenario != "" {
				tmplPath, err := resolveScenarioTemplate(cmd.Context(), configFromCmd(cmd), s.Scenario)
				if err != nil {
					return err
				}
				cluster.Template = tmplPath
			}

			if err := loadLicensesInto(&cluster.EnvVars); err != nil {
				return err
			}

			existing, err := lima.GetClusterInstances(cluster.Name)
			if err != nil {
				return err
			}

			if len(existing) == 0 {
				prefixMatches, err := lima.GetInstancesByPrefix(cluster.Name)
				if err != nil {
					return err
				}
				if len(prefixMatches) > 0 {
					return fmt.Errorf("cluster %s already exists", cluster.Name)
				}
				return cluster.CreateClusterContext(cmd.Context(), false)
			}

			stopped := lima.GetInstancesByStatus(existing, "stopped")
			if len(stopped) > 0 {
				if err := lima.RunAllContext(cmd.Context(), lima.Names(stopped), lima.Parallelism(), 1, lima.StartLimaVMContext); err != nil {
					return err
				}
			}

			existingServers := uint8(len(lima.GetServerInstances(existing)))
			existingClients := uint8(len(lima.GetClientInstances(existing)))
			countsMatch := existingServers == cluster.NumServers && existingClients == cluster.NumClients
			if countsMatch {
				for _, g := range cluster.Groups {
					if uint8(len(lima.GetGroupInstances(existing, g.Name))) != g.Count {
						countsMatch = false
						break
					}
				}
			}
			if countsMatch {
				if len(stopped) == 0 {
					fmt.Fprintf(cmd.OutOrStdout(), "Cluster %s is already up to date.\n", cluster.Name)
				}
				return nil
			}

			return cluster.CreateClusterContext(cmd.Context(), true)
		},
	}

	c.Flags().StringVarP(&file, "file", "f", spec.DefaultFile, "path to the cluster manifest file")
	c.Flags().BoolVar(&force, "force", false, "allow scaling down VMs when reconciling an existing cluster")

	return c
}

func newDownCmd() *cobra.Command {
	var file string
	var force bool

	c := &cobra.Command{
		Use:   "down",
		Short: "Stop and destroy the cluster declared in a shikari.yaml manifest",
		Long: `Stop and destroy all VMs belonging to the cluster declared in shikari.yaml.

Example:

$ shikari down
$ shikari down -f path/to/shikari.yaml`,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := spec.Load(file)
			if err != nil {
				return err
			}

			instances, err := lima.GetClusterInstances(s.Name)
			if err != nil {
				return err
			}
			if len(instances) == 0 {
				return fmt.Errorf("no instances in the cluster %s", s.Name)
			}

			if !force {
				running := lima.GetInstancesByStatus(instances, "running")
				if len(running) > 0 {
					if err := lima.RunAllContext(cmd.Context(), lima.Names(running), lima.Parallelism(), 0, lima.StopLimaVMContext); err != nil {
						return err
					}
				}
			}

			return destroyVM(cmd.Context(), instances, force)
		},
	}

	c.Flags().StringVarP(&file, "file", "f", spec.DefaultFile, "path to the cluster manifest file")
	c.Flags().BoolVar(&force, "force", false, "force immediate destruction without stopping VMs first")

	return c
}

func init() {
	rootCmd.AddCommand(upCmd)
	rootCmd.AddCommand(downCmd)
}
