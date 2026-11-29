/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

type productSpec struct {
	addrVar        string
	caCertVar      string
	tokenVar       string
	insecureVar    string
	insecureVal    string
	httpPort       int
	httpsPort      int
	bootstrapToken string
}

type envEntry struct {
	Key   string
	Value string
}

var productSpecs = map[string]productSpec{
	"consul": {
		addrVar:        "CONSUL_HTTP_ADDR",
		caCertVar:      "CONSUL_CACERT",
		tokenVar:       "CONSUL_HTTP_TOKEN",
		insecureVar:    "CONSUL_HTTP_SSL_VERIFY",
		insecureVal:    "false",
		httpPort:       8500,
		httpsPort:      8501,
		bootstrapToken: "root",
	},
	"nomad": {
		addrVar:        "NOMAD_ADDR",
		caCertVar:      "NOMAD_CACERT",
		tokenVar:       "NOMAD_TOKEN",
		insecureVar:    "NOMAD_SKIP_VERIFY",
		insecureVal:    "true",
		httpPort:       4646,
		httpsPort:      4646,
		bootstrapToken: "00000000-0000-0000-0000-000000000000",
	},
	"vault": {
		addrVar:     "VAULT_ADDR",
		caCertVar:   "VAULT_CACERT",
		insecureVar: "VAULT_SKIP_VERIFY",
		insecureVal: "true",
		httpPort:    8200,
		httpsPort:   8200,
	},
	"boundary": {
		// ref: https://developer.hashicorp.com/boundary/docs/commands#environment-variables
		addrVar:     "BOUNDARY_ADDR",
		caCertVar:   "BOUNDARY_CACERT",
		insecureVar: "BOUNDARY_TLS_INSECURE",
		insecureVal: "true",
		httpPort:    9200,
		httpsPort:   9200,
	},
}

var (
	validProducts = []string{"consul", "nomad", "vault", "boundary", "k3s"}
	validShells   = []string{"posix", "fish", "powershell", "json"}
)

var envCmd = newEnvCmd()

func newEnvCmd() *cobra.Command {
	var opts ClientConfigOpts

	c := &cobra.Command{
		Use:   "env",
		Short: "Prints client config environment variables",
		Long: `Prints client config environment variables.
Multiple product names can be passed separated by comma.

For example:
shikari env -n murphy --tls consul,nomad
export CONSUL_HTTP_ADDR=https://xxx.xxx
export CONSUL_CACERT=xxx/consul-agent-ca.pem
export NOMAD_ADDR=https://xxx.xxx
export NOMAD_CACERT=xxx/nomad-agent-ca.pem

The first running server is used, unless one is picked with --server:
shikari env -n murphy -s srv-02 nomad`,
		RunE: func(cmd *cobra.Command, args []string) error {
			shellFmt := opts.shellFormat()
			if !isValidShell(shellFmt) {
				return fmt.Errorf("invalid shell format %q. Supported shell formats %v", shellFmt, validShells)
			}

			instances, err := lima.GetClusterInstances(opts.Name)
			if err != nil {
				return err
			}

			if len(instances) == 0 {
				return fmt.Errorf("cluster \"%s\" not found", opts.Name)
			}

			if len(args) == 0 {
				return fmt.Errorf("no product name passed as argument. Supported product names %v", validProducts)
			}

			// List the VMs once, for all the products
			runOpts := opts
			runOpts.instances = instances
			runOpts.out = cmd.OutOrStdout()
			products := strings.Split(args[0], ",")

			if shellFmt == "json" {
				return runOpts.printProductsJSON(products)
			}

			var errs []error
			for _, product := range products {
				if isValidProduct(product) {
					if err := runOpts.printClientConfigEnvs(product); err != nil {
						errs = append(errs, err)
					}
				} else {
					errs = append(errs, fmt.Errorf("invalid product name %s. Supported product names %v", product, validProducts))
				}
			}

			return errors.Join(errs...)
		},
	}

	addNameFlag(c, &opts.Name, true)
	c.Flags().BoolVarP(&opts.ACL, "acl", "a", false, "prints the ACL token variables")
	c.Flags().BoolVarP(&opts.TLS, "tls", "t", false, "prints the TLS variables")
	c.Flags().BoolVarP(&opts.Insecure, "insecure", "i", false, "prints the skip TLS Verify variables")
	c.Flags().BoolVarP(&opts.Unset, "unset", "u", false, "unset the variables instead of export")
	c.Flags().StringVarP(&opts.Server, "server", "s", "", "server to point at, eg: srv-02 (default: the first running server)")
	c.Flags().StringVar(&opts.Shell, "shell", "posix", "output shell format: posix, fish, powershell, or json")
	_ = c.RegisterFlagCompletionFunc("server", completeClusterInstances(true))
	_ = c.RegisterFlagCompletionFunc("shell", completeEnvShell)
	c.ValidArgsFunction = completeEnvProducts

	return c
}

func init() {
	rootCmd.AddCommand(envCmd)
}

type ClientConfigOpts struct {
	Name     string
	TLS      bool
	ACL      bool
	Insecure bool
	Unset    bool
	Server   string
	Shell    string

	instances  []lima.LimaVM
	serverAddr string
	out        io.Writer
}

func (c *ClientConfigOpts) shellFormat() string {
	if c.Shell == "" {
		return "posix"
	}
	return c.Shell
}

func isValidProduct(product string) bool {
	for _, p := range validProducts {
		if product == p {
			return true
		}
	}
	return false
}

func isValidShell(shell string) bool {
	for _, s := range validShells {
		if shell == s {
			return true
		}
	}
	return false
}

func (c *ClientConfigOpts) writer() io.Writer {
	if c.out != nil {
		return c.out
	}
	return os.Stdout
}

func (c *ClientConfigOpts) printClientConfigEnvs(product string) error {
	vars, err := c.getProductVariables(product)
	if err != nil {
		return fmt.Errorf("%s: %w", product, err)
	}

	fmt.Fprintln(c.writer(), vars)
	return nil
}

func (c *ClientConfigOpts) printProductsJSON(products []string) error {
	var errs []error
	envMap := map[string]string{}
	var unsetKeys []string

	for _, product := range products {
		if !isValidProduct(product) {
			errs = append(errs, fmt.Errorf("invalid product name %s. Supported product names %v", product, validProducts))
			continue
		}

		entries, keys, err := c.productEntries(product)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", product, err))
			continue
		}

		if c.Unset {
			unsetKeys = append(unsetKeys, keys...)
		} else {
			for _, e := range entries {
				envMap[e.Key] = e.Value
			}
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	enc := json.NewEncoder(c.writer())
	enc.SetIndent("", "  ")
	if c.Unset {
		return enc.Encode(map[string][]string{"unset": unsetKeys})
	}
	return enc.Encode(envMap)
}

func (c *ClientConfigOpts) getProductVariables(product string) (string, error) {
	entries, unsetKeys, err := c.productEntries(product)
	if err != nil {
		return "", err
	}

	shellFmt := c.shellFormat()
	if c.Unset {
		return formatUnset(unsetKeys, shellFmt), nil
	}
	return formatExport(entries, shellFmt), nil
}

func formatExport(entries []envEntry, shellFmt string) string {
	lines := make([]string, 0, len(entries))
	for _, e := range entries {
		switch shellFmt {
		case "fish":
			lines = append(lines, fmt.Sprintf("set -gx %s %s", e.Key, e.Value))
		case "powershell":
			lines = append(lines, fmt.Sprintf(`$env:%s = "%s"`, e.Key, e.Value))
		default:
			lines = append(lines, fmt.Sprintf("export %s=%s", e.Key, e.Value))
		}
	}
	return strings.Join(lines, "\n")
}

func formatUnset(keys []string, shellFmt string) string {
	lines := make([]string, 0, len(keys))
	for _, k := range keys {
		switch shellFmt {
		case "fish":
			lines = append(lines, fmt.Sprintf("set -e %s", k))
		case "powershell":
			lines = append(lines, fmt.Sprintf("Remove-Item Env:%s -ErrorAction SilentlyContinue", k))
		default:
			lines = append(lines, fmt.Sprintf("unset %s", k))
		}
	}
	return strings.Join(lines, "\n")
}

func (c *ClientConfigOpts) productEntries(product string) ([]envEntry, []string, error) {
	if product == "k3s" {
		if c.Unset {
			return nil, []string{"KUBECONFIG"}, nil
		}
		vm, ok := c.firstServer()
		if !ok {
			return nil, nil, fmt.Errorf("instance %s-srv-01 not found", c.Name)
		}
		if err := c.copyK3SKubeConfig(vm); err != nil {
			return nil, nil, fmt.Errorf("error copying KUBECONFIG for cluster %s: %w", c.Name, err)
		}
		return []envEntry{{Key: "KUBECONFIG", Value: fmt.Sprintf("%s/k3s.yaml", vm.Dir)}}, nil, nil
	}

	spec, ok := productSpecs[product]
	if !ok {
		return nil, nil, fmt.Errorf("invalid product name %s. Supported product names %v", product, validProducts)
	}

	if c.Unset {
		keys := []string{spec.addrVar}
		if spec.tokenVar != "" {
			keys = append(keys, spec.tokenVar)
		}
		keys = append(keys, spec.insecureVar, spec.caCertVar)
		return nil, keys, nil
	}

	addr, err := c.getServerAddress()
	if err != nil {
		return nil, nil, err
	}

	scheme := "http://"
	port := spec.httpPort
	if c.TLS {
		scheme = "https://"
		port = spec.httpsPort
	}

	entries := []envEntry{
		{Key: spec.addrVar, Value: fmt.Sprintf("%s%s:%d", scheme, addr, port)},
	}
	if c.TLS {
		entries = append(entries, envEntry{Key: spec.caCertVar, Value: c.getTLSCaCertPath(product)})
	}
	if c.ACL && spec.tokenVar != "" {
		entries = append(entries, envEntry{Key: spec.tokenVar, Value: spec.bootstrapToken})
	}
	if c.Insecure {
		entries = append(entries, envEntry{Key: spec.insecureVar, Value: spec.insecureVal})
	}

	return entries, nil, nil
}

// getServerAddress returns the address of the server picked with --server, or
// else of the first running server. The server is looked up once, so all the
// products point at the same one.
func (c *ClientConfigOpts) getServerAddress() (string, error) {
	if c.serverAddr != "" {
		return c.serverAddr, nil
	}

	server, err := pickServer(c.instances, c.Name, c.Server)
	if err != nil {
		return "", err
	}

	addr := server.GetIPAddress()
	if addr == "" {
		return "", fmt.Errorf("could not get the IP address of %s", server.Name)
	}

	c.serverAddr = addr
	return addr, nil
}

// pickServer returns the named server, eg: srv-02 or murphy-srv-02, or else
// the running server with the lowest number.
func pickServer(instances []lima.LimaVM, clusterName string, server string) (lima.LimaVM, error) {
	servers := lima.GetServerInstances(instances)
	sort.Slice(servers, func(i, j int) bool { return servers[i].Index() < servers[j].Index() })

	if server != "" {
		name := server
		if !strings.HasPrefix(name, clusterName+"-") {
			name = clusterName + "-" + server
		}

		for _, vm := range servers {
			if vm.Name != name {
				continue
			}
			if !strings.EqualFold(vm.Status, "running") {
				return lima.LimaVM{}, fmt.Errorf("server %s is %s, start it with: shikari start -n %s", name, strings.ToLower(vm.Status), clusterName)
			}
			return vm, nil
		}

		return lima.LimaVM{}, fmt.Errorf("server %s not found in the cluster %s, the servers are: %s", name, clusterName, strings.Join(lima.Names(servers), ", "))
	}

	for _, vm := range servers {
		if strings.EqualFold(vm.Status, "running") {
			return vm, nil
		}
	}

	if len(servers) == 0 {
		return lima.LimaVM{}, fmt.Errorf("the cluster %s has no servers", clusterName)
	}

	return lima.LimaVM{}, fmt.Errorf("there are no running servers in the cluster %s (%s), start them with: shikari start -n %s", clusterName, strings.Join(notRunning(servers), ", "), clusterName)
}

// notRunning returns "name (status)" for every instance, eg: murphy-srv-01 (stopped).
func notRunning(instances []lima.LimaVM) []string {
	var states []string
	for _, vm := range instances {
		states = append(states, fmt.Sprintf("%s (%s)", vm.Name, strings.ToLower(vm.Status)))
	}

	return states
}

// firstServer returns the cluster's <name>-srv-01 VM.
func (c *ClientConfigOpts) firstServer() (lima.LimaVM, bool) {
	name := fmt.Sprintf("%s-srv-01", c.Name)

	for _, vm := range c.instances {
		if vm.Name == name {
			return vm, true
		}
	}

	return lima.LimaVM{}, false
}

func (c *ClientConfigOpts) getK3SVariables() (string, error) {
	return c.getProductVariables("k3s")
}

func (c *ClientConfigOpts) copyK3SKubeConfig(vm lima.LimaVM) error {
	cmd := exec.Command("limactl", "copy", vm.Name+":/etc/rancher/k3s/k3s.yaml", vm.Dir)

	if err := cmd.Run(); err != nil {
		return err
	}

	// Set 0600 permission as a best practice
	kubeconfigPath := filepath.Join(vm.Dir, "k3s.yaml")

	return os.Chmod(kubeconfigPath, 0600)
}

func (c *ClientConfigOpts) getTLSCaCertPath(product string) string {
	vm, ok := c.firstServer()
	if !ok {
		return "" // There are no VMs in the cluster
	}

	return fmt.Sprintf("%s/copied-from-guest/%s-agent-ca.pem", vm.GetVMDir(), product)
}
