/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"fmt"
	"sort"
	"strings"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

var sshConfigCmd = newSSHConfigCmd()

func newSSHConfigCmd() *cobra.Command {
	var clusterName string

	c := &cobra.Command{
		Use:   "ssh-config",
		Short: "Print OpenSSH client configuration for cluster VMs",
		Long: `Print OpenSSH client configuration for cluster VMs so editors and
SSH tools can connect directly.

Example:

$ shikari ssh-config -n murphy
$ ssh -F <(shikari ssh-config -n murphy) lima-murphy-srv-01`,
		RunE: func(cmd *cobra.Command, args []string) error {
			vms, err := lima.ListInstances()
			if err != nil {
				return err
			}

			if clusterName != "" {
				vms = lima.FilterClusterInstances(vms, clusterName)
				if len(vms) == 0 {
					return fmt.Errorf("cluster %s not found", clusterName)
				}
			} else {
				vms = lima.FilterShikariInstances(vms)
			}

			sort.Slice(vms, func(i, j int) bool { return vms[i].Name < vms[j].Name })

			var blocks []string
			for _, vm := range vms {
				cfg, err := lima.ShowSSHConfigContext(cmd.Context(), vm.Name)
				if err != nil {
					return err
				}
				if trimmed := strings.TrimSpace(cfg); trimmed != "" {
					blocks = append(blocks, trimmed)
				}
			}

			if len(blocks) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), strings.Join(blocks, "\n\n"))
			}
			return nil
		},
	}

	addNameFlag(c, &clusterName, false)

	return c
}

func init() {
	rootCmd.AddCommand(sshConfigCmd)
}
