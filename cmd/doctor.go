/*
Copyright © 2024 Ranjandas Athiyanathum Poyil thejranjan@gmail.com
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"text/tabwriter"

	lima "github.com/ranjandas/shikari/app/lima"
	"github.com/spf13/cobra"
)

type doctorCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"` // ok, warn, fail
	Detail string `json:"detail"`
}

var (
	minLimaVersion   = semver{0, 17, 0}
	limaVersionRegex = regexp.MustCompile(`v?(\d+)\.(\d+)\.(\d+)`)
)

type semver struct {
	major, minor, patch int
}

func (v semver) atLeast(other semver) bool {
	if v.major != other.major {
		return v.major > other.major
	}
	if v.minor != other.minor {
		return v.minor > other.minor
	}
	return v.patch >= other.patch
}

func (v semver) String() string {
	return fmt.Sprintf("v%d.%d.%d", v.major, v.minor, v.patch)
}

func parseLimaVersion(output string) (semver, error) {
	match := limaVersionRegex.FindStringSubmatch(output)
	if match == nil {
		return semver{}, fmt.Errorf("could not parse limactl version from %q", strings.TrimSpace(output))
	}

	major, _ := strconv.Atoi(match[1])
	minor, _ := strconv.Atoi(match[2])
	patch, _ := strconv.Atoi(match[3])
	return semver{major, minor, patch}, nil
}

var doctorCmd = newDoctorCmd()

func newDoctorCmd() *cobra.Command {
	var output string

	c := &cobra.Command{
		Use:   "doctor",
		Short: "Check local prerequisites and environment readiness",
		Long:  `Check local prerequisites such as limactl version, networking, licenses, and existing clusters.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDoctor(cmd.OutOrStdout(), output)
		},
	}

	c.Flags().StringVarP(&output, "output", "o", "table", "output format: table or json")
	_ = c.RegisterFlagCompletionFunc("output", completeListOutput)

	return c
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}

func runDoctor(out io.Writer, output string) error {
	if output != "table" && output != "json" {
		return fmt.Errorf("unknown output format %q, use table or json", output)
	}

	checks := collectDoctorChecks()

	if output == "json" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		if err := enc.Encode(checks); err != nil {
			return err
		}
	} else {
		w := tabwriter.NewWriter(out, 4, 8, 4, ' ', 0)
		fmt.Fprintln(w, "CHECK\tSTATUS\tDETAIL")
		for _, chk := range checks {
			fmt.Fprintf(w, "%s\t%s\t%s\n", chk.Name, chk.Status, chk.Detail)
		}
		if err := w.Flush(); err != nil {
			return err
		}
	}

	var failed []string
	for _, chk := range checks {
		if chk.Status == "fail" {
			failed = append(failed, chk.Name)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("doctor checks failed: %s", strings.Join(failed, ", "))
	}

	return nil
}

func collectDoctorChecks() []doctorCheck {
	var checks []doctorCheck

	// 1. Host OS / arch / CPUs
	hostDetail := fmt.Sprintf("%s/%s (default Lima arch: %s, host CPUs: %d)", runtime.GOOS, runtime.GOARCH, defaultArch(), runtime.NumCPU())
	hostStatus := "ok"
	if runtime.GOOS != "darwin" {
		hostStatus = "warn"
		hostDetail += "; Linux is untested, ensure your template configures host-reachable networking"
	}
	checks = append(checks, doctorCheck{Name: "host", Status: hostStatus, Detail: hostDetail})

	// 2. limactl availability & minimum version
	limaCheck := checkLimaTool()
	checks = append(checks, limaCheck)

	// 3. Network backend hint
	checks = append(checks, checkNetworkBackend(runtime.GOOS))

	// 4. License directory check
	checks = append(checks, checkLicenses())

	// 5. Existing clusters summary (when limactl is working)
	if limaCheck.Status == "ok" {
		checks = append(checks, checkClustersSummary())
	}

	return checks
}

func checkLimaTool() doctorCheck {
	path, err := exec.LookPath("limactl")
	if err != nil {
		return doctorCheck{Name: "limactl", Status: "fail", Detail: "limactl not found on PATH (install Lima >= v0.17.0)"}
	}

	raw, err := exec.Command(path, "--version").CombinedOutput()
	if err != nil {
		return doctorCheck{Name: "limactl", Status: "fail", Detail: fmt.Sprintf("limactl --version failed: %v", err)}
	}

	ver, err := parseLimaVersion(string(raw))
	if err != nil {
		return doctorCheck{Name: "limactl", Status: "warn", Detail: fmt.Sprintf("%s (%v)", path, err)}
	}

	if !ver.atLeast(minLimaVersion) {
		return doctorCheck{Name: "limactl", Status: "fail", Detail: fmt.Sprintf("%s at %s is below minimum required %s", ver, path, minLimaVersion)}
	}

	return doctorCheck{Name: "limactl", Status: "ok", Detail: fmt.Sprintf("%s (%s)", ver, path)}
}

func checkNetworkBackend(goos string) doctorCheck {
	if goos == "darwin" {
		candidates := []string{
			"/opt/socket_vmnet/bin/socket_vmnet",
			"/opt/homebrew/opt/socket_vmnet/bin/socket_vmnet",
			"/usr/local/opt/socket_vmnet/bin/socket_vmnet",
		}
		for _, p := range candidates {
			if _, err := os.Stat(p); err == nil {
				return doctorCheck{Name: "network", Status: "ok", Detail: fmt.Sprintf("socket_vmnet found at %s", p)}
			}
		}
		if p, err := exec.LookPath("socket_vmnet"); err == nil {
			return doctorCheck{Name: "network", Status: "ok", Detail: fmt.Sprintf("socket_vmnet found at %s", p)}
		}
		return doctorCheck{Name: "network", Status: "warn", Detail: "socket_vmnet not found; install socket_vmnet or pass --network vzNAT"}
	}

	return doctorCheck{Name: "network", Status: "ok", Detail: "non-macOS host; use a Lima network such as --network lima:user-v2"}
}

func checkLicenses() doctorCheck {
	licenses, err := findLicenses()
	if err != nil {
		return doctorCheck{Name: "licenses", Status: "fail", Detail: fmt.Sprintf("could not scan ~/.shikari/*.hclic: %v", err)}
	}
	if len(licenses) == 0 {
		return doctorCheck{Name: "licenses", Status: "ok", Detail: "no auto-loaded *.hclic files in ~/.shikari"}
	}

	var empty []string
	var keys []string
	for _, p := range licenses {
		data, err := os.ReadFile(p)
		if err != nil {
			return doctorCheck{Name: "licenses", Status: "fail", Detail: fmt.Sprintf("cannot read %s: %v", p, err)}
		}
		if strings.TrimSpace(string(data)) == "" {
			empty = append(empty, p)
			continue
		}
		keys = append(keys, licenseEnvVarKey(p))
	}

	if len(empty) > 0 {
		return doctorCheck{Name: "licenses", Status: "warn", Detail: fmt.Sprintf("empty license file(s): %s", strings.Join(empty, ", "))}
	}

	return doctorCheck{Name: "licenses", Status: "ok", Detail: fmt.Sprintf("%d license(s) ready: %s", len(keys), strings.Join(keys, ", "))}
}

func checkClustersSummary() doctorCheck {
	vms, err := lima.ListInstances()
	if err != nil {
		return doctorCheck{Name: "clusters", Status: "warn", Detail: fmt.Sprintf("could not list Lima VMs: %v", err)}
	}

	shikariVMs := lima.FilterShikariInstances(vms)
	clusters := map[string]struct{}{}
	running := 0
	for _, vm := range shikariVMs {
		clusters[vm.ClusterName()] = struct{}{}
		if strings.EqualFold(vm.Status, "running") {
			running++
		}
	}

	return doctorCheck{
		Name:   "clusters",
		Status: "ok",
		Detail: fmt.Sprintf("%d cluster(s), %d VM(s) (%d running)", len(clusters), len(shikariVMs), running),
	}
}
