/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

var statusCmd = newStatusCmd()

func newStatusCmd() *cobra.Command {
	var clusterName string
	var productsRaw string
	var output string

	c := &cobra.Command{
		Use:   "status",
		Short: "Show cluster node status and product health checks",
		Long: `Show per-node state and IP for a cluster along with product health checks
(such as consul members, nomad node status, vault status, and k3s nodes).

By default, running products are auto-detected on the first running server.
Pass --products to check a specific comma-separated list of products.

Examples:

$ shikari status -n murphy
$ shikari status -n murphy --products consul,nomad
$ shikari status -n murphy -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var products []string
			if strings.TrimSpace(productsRaw) != "" {
				for _, p := range strings.Split(productsRaw, ",") {
					p = strings.TrimSpace(p)
					if p == "" {
						continue
					}
					if !isValidProduct(p) {
						return fmt.Errorf("invalid product name %q. Supported product names %v", p, validProducts)
					}
					products = append(products, p)
				}
			}
			return runStatus(cmd.Context(), cmd.OutOrStdout(), clusterName, products, output)
		},
	}

	addNameFlag(c, &clusterName, true)
	c.Flags().StringVar(&productsRaw, "products", "", "comma-separated products to check (default: auto-detect)")
	c.Flags().StringVarP(&output, "output", "o", "table", "output format: table or json")
	_ = c.RegisterFlagCompletionFunc("output", completeListOutput)

	return c
}

type statusNode struct {
	Name   string `json:"name"`
	Role   string `json:"role"`
	Status string `json:"status"`
	IP     string `json:"ip"`
	Arch   string `json:"arch"`
}

type productHealth struct {
	Name   string `json:"name"`
	Status string `json:"status"` // healthy, unhealthy
	Output string `json:"output"`
}

type clusterStatus struct {
	Cluster  string          `json:"cluster"`
	Scenario string          `json:"scenario,omitempty"`
	Nodes    []statusNode    `json:"nodes"`
	Products []productHealth `json:"products"`
}

func runStatus(ctx context.Context, out io.Writer, clusterName string, requestedProducts []string, output string) error {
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

	sort.Slice(instances, func(i, j int) bool { return instances[i].Name < instances[j].Name })
	addresses := lima.GetIPAddresses(instances)

	report := clusterStatus{
		Cluster:  clusterName,
		Scenario: instances[0].GetScenarioNameFromEnv(),
		Nodes:    make([]statusNode, 0, len(instances)),
		Products: []productHealth{},
	}

	for _, vm := range instances {
		role := "client"
		if vm.IsServer() {
			role = "server"
		}
		report.Nodes = append(report.Nodes, statusNode{
			Name:   vm.Name,
			Role:   role,
			Status: vm.Status,
			IP:     addresses[vm.Name],
			Arch:   vm.Arch,
		})
	}

	if srv, err := pickServer(instances, clusterName, ""); err == nil {
		products := requestedProducts
		if len(products) == 0 {
			products = detectRunningProducts(ctx, srv.Name)
		}
		for _, product := range products {
			report.Products = append(report.Products, checkProductStatus(ctx, srv.Name, product))
		}
	}

	if output == "json" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}

	fmt.Fprintf(out, "Cluster: %s", report.Cluster)
	if report.Scenario != "" {
		fmt.Fprintf(out, " (scenario: %s)", report.Scenario)
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out)

	w := tabwriter.NewWriter(out, 4, 8, 4, ' ', 0)
	fmt.Fprintln(w, "VM NAME\tROLE\tSTATUS\tIP\tARCH")
	for _, n := range report.Nodes {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", n.Name, n.Role, n.Status, n.IP, n.Arch)
	}
	if err := w.Flush(); err != nil {
		return err
	}

	for _, p := range report.Products {
		fmt.Fprintf(out, "\n--- %s (%s) ---\n", p.Name, p.Status)
		if p.Output != "" {
			fmt.Fprintln(out, p.Output)
		}
	}

	return nil
}

func detectRunningProducts(ctx context.Context, vmName string) []string {
	const detectScript = `for p in consul nomad vault boundary k3s; do
  if systemctl is-active --quiet "$p" 2>/dev/null || pgrep -x "$p" >/dev/null 2>&1; then
    echo "$p"
  fi
done`

	var stdout, stderr bytes.Buffer
	if err := lima.ExecLimaVMTo(ctx, vmName, []string{detectScript}, &stdout, &stderr); err != nil {
		return nil
	}

	var detected []string
	for _, line := range strings.Split(stdout.String(), "\n") {
		p := strings.TrimSpace(line)
		if isValidProduct(p) {
			detected = append(detected, p)
		}
	}
	return detected
}

func checkProductStatus(ctx context.Context, vmName string, product string) productHealth {
	cmdLine := productStatusCommand(product)
	var stdout, stderr bytes.Buffer
	err := lima.ExecLimaVMTo(ctx, vmName, []string{cmdLine}, &stdout, &stderr)

	outText := strings.TrimSpace(stdout.String())
	if outText == "" {
		outText = strings.TrimSpace(stderr.String())
	}

	status := "healthy"
	if err != nil {
		status = "unhealthy"
		if outText == "" {
			outText = err.Error()
		}
	}

	return productHealth{
		Name:   product,
		Status: status,
		Output: outText,
	}
}

func productStatusCommand(product string) string {
	switch product {
	case "consul":
		return "consul members"
	case "nomad":
		return "nomad node status"
	case "vault":
		return "vault status"
	case "boundary":
		return "systemctl is-active boundary"
	case "k3s":
		return "kubectl --kubeconfig /etc/rancher/k3s/k3s.yaml get nodes"
	default:
		return "true"
	}
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
