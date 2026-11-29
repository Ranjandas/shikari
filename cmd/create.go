/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"fmt"

	"github.com/ranjandas/shikari/app/lima"
	"github.com/ranjandas/shikari/app/shikari"
	"github.com/spf13/cobra"
)

var createCmd = newCreateCmd()

func newCreateCmd() *cobra.Command {
	var opts shikari.ShikariCluster
	var scenarioSpec string
	var groupSpecs []string

	c := &cobra.Command{
		Use:   "create",
		Short: "Creates multiple VMs to form a cluster.",
		Long: `Creates multiple VMs to form a cluster

For example:

$ shikari create --name murphy --servers 3  --clients 3 --template hashibox --env CONSUL_LICENSE=$(cat consul.hclic)

The above command will create a 3 server and 3 client cluster, each vm
carrying the name as a prefix to easily identify.
`,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return loadLicensesInto(&opts.EnvVars)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if scenarioSpec != "" {
				if cmd.Flags().Changed("template") {
					return fmt.Errorf("cannot use --scenario and --template together")
				}
				tmplPath, err := resolveScenarioTemplate(cmd.Context(), configFromCmd(cmd), scenarioSpec)
				if err != nil {
					return err
				}
				opts.Template = tmplPath
			}

			groups, err := parseGroupSpecs(groupSpecs)
			if err != nil {
				return err
			}
			opts.Groups = groups

			// Deliberately broader than cluster membership: refuse to create when
			// any Lima VM shares the "<name>-" prefix, to avoid name collisions.
			instances, err := lima.GetInstancesByPrefix(opts.Name)
			if err != nil {
				return err
			}

			if len(instances) > 0 {
				return fmt.Errorf("cluster %s already exists", opts.Name)
			}

			return opts.CreateClusterContext(cmd.Context(), false)
		},
	}

	c.Flags().Uint8VarP(&opts.NumServers, "servers", "s", 1, "number of servers")
	c.Flags().Uint8VarP(&opts.NumClients, "clients", "c", 0, "number of clients")
	c.Flags().StringArrayVarP(&groupSpecs, "group", "g", []string{}, "additional named node group in the form name=count (can be used multiple times, eg: vault=1)")
	addNameFlag(c, &opts.Name, true)
	c.Flags().StringVarP(&opts.Arch, "arch", "a", defaultArch(), "the architecture of the VM (supported by Lima), defaults to the host architecture. Eg: aarch64, x86_64")
	c.Flags().StringVarP(&opts.Template, "template", "t", "./hashibox.yaml", "name of lima template for the VMs")
	c.Flags().StringVar(&scenarioSpec, "scenario", "", "name of a scenario (eg: nomad-consul-quickstart[@ref]); pulled automatically if not cached locally")
	c.Flags().StringArrayVarP(&opts.EnvVars, "env", "e", []string{}, "environment variables for the VMs, in the form key=value (can be used multiple times)")
	c.Flags().StringVarP(&opts.ImgPath, "image", "i", "", "path to the disk image (qcow2 or raw) to be used for the VMs, overriding the one in the template")
	c.Flags().BoolVar(&opts.Ordered, "ordered", false, "spawn server VMs before client VMs and inject SHIKARI_SERVER_IPS into clients")
	c.Flags().BoolVar(&opts.Rollback, "rollback", false, "delete newly created VMs if cluster creation fails partway")
	addResourceFlags(c, &opts)

	c.MarkFlagRequired("servers")

	return c
}

func init() {
	rootCmd.AddCommand(createCmd)
}
