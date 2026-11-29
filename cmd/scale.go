/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"fmt"
	"os"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/ranjandas/shikari/app/shikari"
	"github.com/spf13/cobra"
)

var scaleCmd = newScaleCmd()

func newScaleCmd() *cobra.Command {
	var opts shikari.ShikariCluster
	var groupSpecs []string

	c := &cobra.Command{
		Use:   "scale",
		Short: "Scale the number of VMs in the cluster",
		Long:  `Scale the number of VMs in the cluster`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return loadLicensesInto(&opts.EnvVars)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			instances, err := lima.GetClusterInstances(opts.Name)
			if err != nil {
				return err
			}

			if len(instances) == 0 {
				return fmt.Errorf("cluster %s not found", opts.Name)
			}

			groups, err := parseGroupSpecs(groupSpecs)
			if err != nil {
				return err
			}
			opts.Groups = groups

			opts.ServersSet = cmd.Flags().Changed("servers")
			opts.ClientsSet = cmd.Flags().Changed("clients")

			warning := opts.InheritFromCluster(instances, shikari.InheritFlags{
				Arch:         cmd.Flags().Changed("arch"),
				Template:     cmd.Flags().Changed("template"),
				Image:        cmd.Flags().Changed("image"),
				Network:      cmd.Flags().Changed("network"),
				CPUs:         cmd.Flags().Changed("cpus"),
				ServerCPUs:   cmd.Flags().Changed("server-cpus"),
				ClientCPUs:   cmd.Flags().Changed("client-cpus"),
				Memory:       cmd.Flags().Changed("memory"),
				ServerMemory: cmd.Flags().Changed("server-memory"),
				ClientMemory: cmd.Flags().Changed("client-memory"),
				Disk:         cmd.Flags().Changed("disk"),
				ServerDisk:   cmd.Flags().Changed("server-disk"),
				ClientDisk:   cmd.Flags().Changed("client-disk"),
			})
			if warning != "" {
				fmt.Fprintln(os.Stderr, "Warning:", warning)
			}

			return opts.CreateClusterContext(cmd.Context(), true)
		},
	}

	c.Flags().Uint8VarP(&opts.NumServers, "servers", "s", 0, "number of servers")
	c.Flags().Uint8VarP(&opts.NumClients, "clients", "c", 0, "number of clients")
	c.Flags().StringArrayVarP(&groupSpecs, "group", "g", []string{}, "named node group target count in the form name=count (can be used multiple times, eg: vault=2)")
	addNameFlag(c, &opts.Name, true)
	c.Flags().StringVarP(&opts.Template, "template", "t", "./hashibox.yaml", "name of lima template for the VMs (defaults to the template the cluster was created with)")
	c.Flags().StringArrayVarP(&opts.EnvVars, "env", "e", []string{}, "environment variables for the VMs, in the form key=value (can be used multiple times)")
	c.Flags().StringVarP(&opts.ImgPath, "image", "i", "", "path to the disk image (qcow2 or raw) to be used for the VMs, overriding the one in the template")
	c.Flags().BoolVarP(&opts.Force, "force", "f", false, "force scaling down of the cluster VMs")
	c.Flags().StringVar(&opts.PreDestroy, "pre-destroy", "", "command to run inside each VM being removed during scale down before deleting it")
	c.Flags().StringVarP(&opts.Arch, "arch", "a", defaultArch(), "the architecture of the VM (supported by Lima), defaults to the arch of the cluster. Eg: aarch64, x86_64")
	addResourceFlags(c, &opts)

	c.MarkFlagsOneRequired("clients", "servers", "group")

	return c
}

func init() {
	rootCmd.AddCommand(scaleCmd)
}
