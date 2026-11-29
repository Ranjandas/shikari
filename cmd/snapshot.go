/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"text/tabwriter"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

var snapshotCmd = newSnapshotCmd()

func newSnapshotCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "snapshot",
		Short: "Create, apply, list, and delete cluster snapshots",
		Long: `Create, apply, list, and delete Lima snapshots across all VMs in a cluster.

Examples:

$ shikari snapshot create -n murphy --tag clean
$ shikari snapshot list -n murphy
$ shikari snapshot apply -n murphy --tag clean
$ shikari snapshot delete -n murphy --tag clean`,
	}

	c.AddCommand(
		newSnapshotActionCmd("create", nil, "Create a snapshot across all VMs in a cluster", lima.SnapshotCreateContext),
		newSnapshotActionCmd("apply", []string{"restore"}, "Apply (restore) a snapshot across all VMs in a cluster", lima.SnapshotApplyContext),
		newSnapshotActionCmd("delete", []string{"rm"}, "Delete a snapshot across all VMs in a cluster", lima.SnapshotDeleteContext),
		newSnapshotListCmd(),
	)

	return c
}

func newSnapshotActionCmd(use string, aliases []string, short string, fn func(context.Context, string, string) error) *cobra.Command {
	var clusterName string
	var tag string

	c := &cobra.Command{
		Use:     use + " [tag]",
		Aliases: aliases,
		Short:   short,
		RunE: func(cmd *cobra.Command, args []string) error {
			snapshotTag := tag
			if snapshotTag == "" && len(args) > 0 {
				snapshotTag = args[0]
			}
			if strings.TrimSpace(snapshotTag) == "" {
				return fmt.Errorf("snapshot tag is required (pass --tag <name> or a positional argument)")
			}

			instances, err := lima.GetClusterInstances(clusterName)
			if err != nil {
				return err
			}
			if len(instances) == 0 {
				return fmt.Errorf("cluster %s not found", clusterName)
			}

			return lima.RunAllContext(cmd.Context(), lima.Names(instances), lima.Parallelism(), 0, func(ctx context.Context, vmName string) error {
				return fn(ctx, vmName, snapshotTag)
			})
		},
	}

	addNameFlag(c, &clusterName, true)
	c.Flags().StringVar(&tag, "tag", "", "snapshot tag name")

	return c
}

type vmSnapshots struct {
	VM        string   `json:"vm"`
	Snapshots []string `json:"snapshots"`
}

func newSnapshotListCmd() *cobra.Command {
	var clusterName string
	var output string

	c := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List snapshots for all VMs in a cluster",
		RunE: func(cmd *cobra.Command, args []string) error {
			return listClusterSnapshots(cmd.Context(), cmd.OutOrStdout(), clusterName, output)
		},
	}

	addNameFlag(c, &clusterName, true)
	c.Flags().StringVarP(&output, "output", "o", "table", "output format: table or json")
	_ = c.RegisterFlagCompletionFunc("output", completeListOutput)

	return c
}

func listClusterSnapshots(ctx context.Context, out io.Writer, clusterName string, output string) error {
	if output != "table" && output != "json" {
		return fmt.Errorf("unknown output format %q, use table or json", output)
	}

	instances, err := lima.GetClusterInstances(clusterName)
	if err != nil {
		return err
	}
	if len(instances) == 0 {
		return fmt.Errorf("cluster %s not found", clusterName)
	}

	var mu sync.Mutex
	byVM := make(map[string][]string, len(instances))

	if err := lima.RunAllContext(ctx, lima.Names(instances), lima.Parallelism(), 0, func(ctx context.Context, vmName string) error {
		tags, err := lima.SnapshotListContext(ctx, vmName)
		if err != nil {
			return err
		}
		mu.Lock()
		byVM[vmName] = tags
		mu.Unlock()
		return nil
	}); err != nil {
		return err
	}

	results := make([]vmSnapshots, 0, len(instances))
	for _, vm := range instances {
		tags := byVM[vm.Name]
		if tags == nil {
			tags = []string{}
		}
		results = append(results, vmSnapshots{VM: vm.Name, Snapshots: tags})
	}

	if output == "json" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(results)
	}

	w := tabwriter.NewWriter(out, 4, 8, 4, ' ', 0)
	fmt.Fprintln(w, "VM NAME\tSNAPSHOTS")
	for _, r := range results {
		fmt.Fprintf(w, "%s\t%s\n", r.VM, strings.Join(r.Snapshots, ", "))
	}
	return w.Flush()
}

func init() {
	rootCmd.AddCommand(snapshotCmd)
}
