/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

var waitCmd = newWaitCmd()

func newWaitCmd() *cobra.Command {
	var clusterName string
	var timeout time.Duration
	var interval time.Duration
	var productsRaw string

	c := &cobra.Command{
		Use:   "wait",
		Short: "Wait until all VMs and provisioning scripts in a cluster are ready",
		Long: `Wait blocks until every VM in the cluster is running, has a host-reachable IP,
and has finished cloud-init/provisioning. Optionally pass --products to also
wait for product health checks (consul, nomad, vault, boundary, k3s).

Example:

$ shikari wait -n murphy --timeout 5m
$ shikari wait -n murphy --products consul,nomad`,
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

			return waitForCluster(cmd.Context(), cmd.OutOrStdout(), clusterName, timeout, interval, products)
		},
	}

	addNameFlag(c, &clusterName, true)
	c.Flags().DurationVar(&timeout, "timeout", 5*time.Minute, "maximum time to wait before failing")
	c.Flags().DurationVar(&interval, "interval", 3*time.Second, "polling interval between readiness checks")
	c.Flags().StringVar(&productsRaw, "products", "", "comma-separated products to verify health for (consul,nomad,vault,boundary,k3s)")

	return c
}

type waitFatalError struct {
	err error
}

func (e waitFatalError) Error() string { return e.err.Error() }
func (e waitFatalError) Unwrap() error { return e.err }

func waitForCluster(ctx context.Context, out io.Writer, clusterName string, timeout, interval time.Duration, products []string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if timeout <= 0 {
		return fmt.Errorf("timeout must be greater than 0")
	}
	if interval <= 0 {
		interval = time.Second
	}

	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var lastPending string
	for {
		pending, err := checkClusterReadiness(waitCtx, clusterName, products)
		if err != nil {
			var fatal waitFatalError
			if errors.As(err, &fatal) {
				return fatal.err
			}
			if waitCtx.Err() == nil || lastPending == "" {
				lastPending = err.Error()
			}
		} else if len(pending) == 0 {
			fmt.Fprintf(out, "Cluster %s is ready.\n", clusterName)
			return nil
		} else if waitCtx.Err() == nil || lastPending == "" {
			lastPending = strings.Join(pending, "; ")
		}

		timer := time.NewTimer(interval)
		select {
		case <-waitCtx.Done():
			timer.Stop()
			if errors.Is(waitCtx.Err(), context.DeadlineExceeded) {
				return fmt.Errorf("timed out waiting for cluster %s after %s: %s", clusterName, timeout, lastPending)
			}
			return waitCtx.Err()
		case <-timer.C:
		}
	}
}

func checkClusterReadiness(ctx context.Context, clusterName string, products []string) ([]string, error) {
	instances, err := lima.GetClusterInstances(clusterName)
	if err != nil {
		return nil, err
	}
	if len(instances) == 0 {
		return nil, waitFatalError{err: fmt.Errorf("cluster %s not found", clusterName)}
	}

	var pending []string
	var running []lima.LimaVM
	for _, vm := range instances {
		if !strings.EqualFold(vm.Status, "running") {
			pending = append(pending, fmt.Sprintf("%s is %s", vm.Name, strings.ToLower(vm.Status)))
			continue
		}
		running = append(running, vm)
	}
	if len(pending) > 0 {
		return pending, nil
	}

	addresses := lima.GetIPAddresses(running)
	for _, vm := range running {
		if addresses[vm.Name] == "" {
			pending = append(pending, fmt.Sprintf("%s has no reachable IP yet", vm.Name))
		}
	}
	if len(pending) > 0 {
		return pending, nil
	}

	const cloudInitCheck = `if command -v cloud-init >/dev/null 2>&1; then cloud-init status; else echo "status: done"; fi`
	for _, vm := range running {
		var stdout, stderr bytes.Buffer
		err := lima.ExecLimaVMTo(ctx, vm.Name, []string{cloudInitCheck}, &stdout, &stderr)
		statusOut := strings.TrimSpace(stdout.String())
		switch {
		case strings.Contains(statusOut, "status: error"):
			return nil, waitFatalError{err: fmt.Errorf("provisioning failed on %s (%s)", vm.Name, statusOut)}
		case strings.Contains(statusOut, "status: done") || strings.Contains(statusOut, "status: disabled"):
			continue
		case err != nil:
			pending = append(pending, fmt.Sprintf("%s provisioning check pending (%v)", vm.Name, err))
		default:
			if statusOut == "" {
				statusOut = "running"
			}
			pending = append(pending, fmt.Sprintf("%s cloud-init %s", vm.Name, statusOut))
		}
	}
	if len(pending) > 0 {
		return pending, nil
	}

	if len(products) > 0 {
		srv, err := pickServer(running, clusterName, "")
		if err != nil {
			return []string{err.Error()}, nil
		}
		for _, product := range products {
			cmdLine := productHealthCommand(product)
			var stdout, stderr bytes.Buffer
			if err := lima.ExecLimaVMTo(ctx, srv.Name, []string{cmdLine}, &stdout, &stderr); err != nil {
				pending = append(pending, fmt.Sprintf("%s not healthy on %s yet", product, srv.Name))
			}
		}
	}

	return pending, nil
}

func productHealthCommand(product string) string {
	switch product {
	case "consul":
		return "consul members"
	case "nomad":
		return "nomad server members"
	case "vault":
		return "vault status"
	case "boundary":
		return "pgrep -x boundary >/dev/null"
	case "k3s":
		return "kubectl --kubeconfig /etc/rancher/k3s/k3s.yaml get nodes"
	default:
		return "true"
	}
}

func init() {
	rootCmd.AddCommand(waitCmd)
}
